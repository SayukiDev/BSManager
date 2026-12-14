package app

/*
#cgo pkg-config: gtk4 webkitgtk-6.0
#include <gtk/gtk.h>
#include <webkit/webkit.h>

static void terminate_web_processes(GtkWidget *widget) {
	if (WEBKIT_IS_WEB_VIEW(widget)) {
		webkit_web_view_terminate_web_process(WEBKIT_WEB_VIEW(widget));
		return;
	}
	for (GtkWidget *c = gtk_widget_get_first_child(widget); c != NULL; c = gtk_widget_get_next_sibling(c)) {
		terminate_web_processes(c);
	}
}
*/
import "C"

import (
	"github.com/wailsapp/wails/v3/pkg/application"
)

// WebKitGTK はウィンドウを破棄しても描画用の WebKitWebProcess を残すため、
// 開閉のたびに 1 プロセス (200MB 以上) ずつ積み上がる。
// 閉じる直前に明示的に終了させ、バックグラウンド常駐時のメモリを抑える。
func releaseWebview(w application.Window) {
	application.InvokeSync(func() {
		native := w.NativeWindow()
		if native == nil {
			return
		}
		C.terminate_web_processes((*C.GtkWidget)(native))
	})
}
