//go:build linux && cgo

// Linux (with CGO + GTK3/WebKit2GTK): native window (or -headless for terminal/browser mode).
package main

/*
#cgo pkg-config: gtk+-3.0 webkit2gtk-4.1
#include <gtk/gtk.h>
#include <webkit2/webkit2.h>
#include <stdlib.h>

static void mv_quit_cb(GtkWidget *w, gpointer data) {
	(void)w;
	(void)data;
	gtk_main_quit();
}

static gboolean mv_quit_idle(gpointer data) {
	(void)data;
	gtk_main_quit();
	return G_SOURCE_REMOVE;
}

static void mv_request_quit(void) {
	g_idle_add(mv_quit_idle, NULL);
}

static GtkWidget* mv_open_window(const char *title, const char *url, const char *icon_path, int w, int h) {
	g_set_prgname("magic-v2ray");
	gtk_init(NULL, NULL);
	GtkWidget *win = gtk_window_new(GTK_WINDOW_TOPLEVEL);
	gtk_window_set_title(GTK_WINDOW(win), title);
	gtk_window_set_default_size(GTK_WINDOW(win), w, h);
	gtk_window_set_position(GTK_WINDOW(win), GTK_WIN_POS_CENTER);
	if (icon_path && icon_path[0] != '\0') {
		gtk_window_set_icon_from_file(GTK_WINDOW(win), icon_path, NULL);
		gtk_window_set_default_icon_from_file(icon_path, NULL);
	}

	GtkWidget *wv = webkit_web_view_new();
	WebKitSettings *ws = webkit_web_view_get_settings(WEBKIT_WEB_VIEW(wv));
	webkit_settings_set_enable_javascript(ws, TRUE);
	webkit_settings_set_javascript_can_access_clipboard(ws, TRUE);

	gtk_container_add(GTK_CONTAINER(win), wv);
	g_signal_connect(win, "destroy", G_CALLBACK(mv_quit_cb), NULL);

	webkit_web_view_load_uri(WEBKIT_WEB_VIEW(wv), url);
	gtk_widget_show_all(win);
	return win;
}

static void mv_run_loop(void) {
	gtk_main();
}
*/
import "C"

import (
	"flag"
	"fmt"
	"log"
	"net"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"syscall"
	"unsafe"
)

var (
	headless    *bool
	autoconnect *bool
	port        *int
	noBrowser   *bool
)

func frontFlags() {
	headless = flag.Bool("headless", false, "run without a native window (serve on 127.0.0.1)")
	autoconnect = flag.Bool("autoconnect", false, "reconnect on startup if proxy was running")
	port = flag.Int("port", 8970, "WebUI port on 127.0.0.1 (used with -headless)")
	noBrowser = flag.Bool("no-browser", false, "do not open the browser (used with -headless)")
}

func fatal(v any) {
	core.stop()
	log.Fatal(v)
}

func findIcon() string {
	exe, _ := os.Executable()
	candidates := []string{
		filepath.Join(filepath.Dir(exe), "magicv2ray.png"),
		"/usr/share/icons/hicolor/256x256/apps/magic-v2ray.png",
	}
	for _, p := range candidates {
		if _, err := os.Stat(p); err == nil {
			return p
		}
	}
	return ""
}

func run() {
	addr := "127.0.0.1:0"
	if *autoconnect {
		if _, err := os.Stat(marker()); err == nil {
			go func() { _ = startByUser() }()
		}
	}

	if *headless {
		addr = fmt.Sprintf("127.0.0.1:%d", *port)
	}
	ln, err := net.Listen("tcp", addr)
	if err != nil {
		fatal(err)
	}
	token, hostPort = randHex(), ln.Addr().String()
	url := "http://" + hostPort + "/?token=" + token

	sig := make(chan os.Signal, 1)
	signal.Notify(sig, os.Interrupt, syscall.SIGTERM)

	if *autoconnect {
		if _, err := os.Stat(marker()); err == nil {
			go func() { _ = startByUser() }()
		}
	}

	if *headless {
		go func() { <-sig; core.stop(); os.Exit(0) }()
		fmt.Println("Magic V2Ray PC:", url)
		fmt.Println("TUN requires root or CAP_NET_ADMIN on xray.")
		if !*noBrowser {
			openBrowser(url)
		}
		fatal(http.Serve(ln, guard(appHandler())))
		return
	}

	if os.Getenv("WEBKIT_DISABLE_DMABUF_RENDERER") == "" {
		os.Setenv("WEBKIT_DISABLE_DMABUF_RENDERER", "1")
	}

	go func() {
		if err := http.Serve(ln, guard(appHandler())); err != nil {
			log.Println(err)
		}
	}()
	go func() {
		<-sig
		C.mv_request_quit()
	}()

	cTitle := C.CString("Magic V2Ray")
	cURL := C.CString(url)
	cIcon := C.CString(findIcon())
	defer C.free(unsafe.Pointer(cTitle))
	defer C.free(unsafe.Pointer(cURL))
	defer C.free(unsafe.Pointer(cIcon))

	C.mv_open_window(cTitle, cURL, cIcon, 1100, 760)
	C.mv_run_loop()
	core.stop()
}

func userAutostartFile() string {
	// dataDir is <cfgDir>/magic_v2ray, so parent is <cfgDir> (~/.config).
	return filepath.Join(filepath.Dir(dataDir), "autostart", "magic-v2ray.desktop")
}

func autostartOn() bool {
	if b, err := os.ReadFile(userAutostartFile()); err == nil {
		s := string(b)
		if strings.Contains(s, "Hidden=true") || strings.Contains(s, "X-GNOME-Autostart-enabled=false") {
			return false
		}
		return true
	}
	_, err := os.Stat("/etc/xdg/autostart/magic-v2ray.desktop")
	return err == nil
}

func setAutostart(on bool) {
	p := userAutostartFile()
	_ = os.MkdirAll(filepath.Dir(p), 0755)
	exe, err := os.Executable()
	if err != nil || exe == "" {
		exe = "/usr/local/bin/magicv2ray-pc"
	}
	hidden, gnome := "true", "false"
	if on {
		hidden, gnome = "false", "true"
	}
	content := fmt.Sprintf("[Desktop Entry]\nType=Application\nName=Magic V2Ray\nComment=Magic V2Ray PC Client (Auto-start)\nExec=%s -autoconnect\nIcon=%s\nTerminal=false\nHidden=%s\nX-GNOME-Autostart-enabled=%s\nStartupWMClass=magic-v2ray\n",
		exe, findIcon(), hidden, gnome)
	_ = os.WriteFile(p, []byte(content), 0644)
}
