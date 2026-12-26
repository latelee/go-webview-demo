package com.gowebview.app;

import android.app.Activity;
import android.os.Bundle;
import android.webkit.WebSettings;
import android.webkit.WebView;
import android.webkit.WebViewClient;
import android.widget.TextView;

import com.gowebview.go.Mobile;

import java.io.File;
import java.io.FileNotFoundException;
import java.io.FileOutputStream;
import java.io.IOException;
import java.io.InputStream;
import java.io.OutputStream;

/**
 * 极简 WebView 壳：
 *  1) 把 APK 内置的 assets/static 解压到可写目录 getFilesDir()/static（每次覆盖，保证与 aar 版本一致）；
 *  2) 调用 gomobile 生成的 Mobile.start(filesDir, PORT) 启动内嵌 Go Web 服务；
 *  3) WebView 打开 http://127.0.0.1:PORT/，服务未就绪时自动重试若干次。
 */
public class MainActivity extends Activity {

    private static final int PORT = 9001;
    private static final String BASE = "http://127.0.0.1:" + PORT + "/";
    private static final int MAX_RETRY = 20;

    private WebView web;
    private int retries = 0;

    @Override
    protected void onCreate(Bundle savedInstanceState) {
        super.onCreate(savedInstanceState);

        File root = getFilesDir();

        // 1) 解压静态资源
        try {
            File staticDir = new File(root, "static");
            copyAssets("static", staticDir);
        } catch (Exception e) {
            showError("静态资源解压失败：" + e.getMessage());
            return;
        }

        // 2) 启动内嵌服务（Start 内部非阻塞，真正监听在后台 goroutine）
        try {
            Mobile.start(root.getAbsolutePath(), PORT);
        } catch (Throwable t) {
            showError("内嵌服务启动失败：" + t.getMessage());
            return;
        }

        // 3) WebView
        web = new WebView(this);
        WebView.setWebContentsDebuggingEnabled(true);
        WebSettings s = web.getSettings();
        s.setJavaScriptEnabled(true);
        s.setDomStorageEnabled(true);
        s.setSupportZoom(true);
        s.setBuiltInZoomControls(true);
        s.setDisplayZoomControls(false);
        s.setUseWideViewPort(true);
        s.setLoadWithOverviewMode(true);
        web.setWebViewClient(new WebViewClient() {
            @Override
            public void onReceivedError(WebView view, int errorCode, String description, String failingUrl) {
                // 服务可能尚未监听，稍后重试
                if (retries++ < MAX_RETRY) {
                    view.postDelayed(new Runnable() {
                        @Override
                        public void run() {
                            view.loadUrl(BASE);
                        }
                    }, 200);
                } else {
                    showError("无法连接内嵌服务，请重试或重装。");
                }
            }
        });
        setContentView(web);

        // 首次加载留一点启动缓冲（onReceivedError 仍会兜底重试）
        web.postDelayed(new Runnable() {
            @Override
            public void run() {
                web.loadUrl(BASE);
            }
        }, 300);
    }

    /**
     * 递归解压 assets。先尝试把 assetPath 当文件打开：成功即复制；
     * 打不开（FileNotFoundException）则视为目录，列出子项递归。
     */
    private void copyAssets(String assetPath, File out) throws IOException {
        InputStream in = openAssetOrNull(assetPath);
        if (in != null) {
            try (InputStream is = in; OutputStream os = new FileOutputStream(out)) {
                byte[] buf = new byte[16384];
                int n;
                while ((n = is.read(buf)) > 0) {
                    os.write(buf, 0, n);
                }
            }
            return;
        }
        String[] children = getAssets().list(assetPath);
        if (children == null || children.length == 0) {
            return; // 空目录
        }
        if (!out.exists() && !out.mkdirs()) {
            throw new IOException("无法创建目录：" + out.getAbsolutePath());
        }
        for (String c : children) {
            copyAssets(assetPath + "/" + c, new File(out, c));
        }
    }

    private InputStream openAssetOrNull(String path) {
        try {
            return getAssets().open(path);
        } catch (FileNotFoundException e) {
            return null; // 目录
        } catch (IOException e) {
            return null;
        }
    }

    private void showError(String msg) {
        TextView tv = new TextView(this);
        tv.setText(msg);
        int p = (int) (16 * getResources().getDisplayMetrics().density);
        tv.setPadding(p, p, p, p);
        setContentView(tv);
    }

    @Override
    public void onBackPressed() {
        if (web != null && web.canGoBack()) {
            web.goBack();
        } else {
            super.onBackPressed();
        }
    }
}
