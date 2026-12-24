//go:build desktop && cgo

package main

/*
#cgo pkg-config: gtk+-3.0 webkit2gtk-4.1
#include <gtk/gtk.h>
#include <gdk/gdkkeysyms.h>
#include <webkit2/webkit2.h>
#include <stdlib.h>
#include <string.h>

static void destroy_window(GtkWidget *widget, gpointer data) {
    gtk_main_quit();
}

static gboolean is_external_http_uri(const char *uri) {
    if (!uri) return FALSE;
    if (strncmp(uri, "http://", 7) != 0 && strncmp(uri, "https://", 8) != 0) return FALSE;
    if (strncmp(uri, "http://localhost:8090", 21) == 0) return FALSE;
    if (strncmp(uri, "http://127.0.0.1:8090", 21) == 0) return FALSE;
    return TRUE;
}

static gboolean on_decide_policy(WebKitWebView *webview, WebKitPolicyDecision *decision, WebKitPolicyDecisionType decision_type, gpointer data) {
    GtkWindow *window = GTK_WINDOW(data);
    if (decision_type == WEBKIT_POLICY_DECISION_TYPE_NEW_WINDOW_ACTION ||
        decision_type == WEBKIT_POLICY_DECISION_TYPE_NAVIGATION_ACTION) {
        WebKitNavigationPolicyDecision *nav_decision = WEBKIT_NAVIGATION_POLICY_DECISION(decision);
        WebKitNavigationAction *nav_action = webkit_navigation_policy_decision_get_navigation_action(nav_decision);
        WebKitURIRequest *req = webkit_navigation_action_get_request(nav_action);
        const char *uri = webkit_uri_request_get_uri(req);

        if (is_external_http_uri(uri)) {
            GError *err = NULL;
            gtk_show_uri_on_window(window, uri, GDK_CURRENT_TIME, &err);
            if (err) {
                g_error_free(err);
            }
            webkit_policy_decision_ignore(decision);
            return TRUE;
        }
    }
    return FALSE;
}

static GtkWidget* on_create_webview(WebKitWebView *webview, WebKitNavigationAction *nav_action, gpointer data) {
    GtkWindow *window = GTK_WINDOW(data);
    WebKitURIRequest *req = webkit_navigation_action_get_request(nav_action);
    const char *uri = webkit_uri_request_get_uri(req);
    if (is_external_http_uri(uri)) {
        GError *err = NULL;
        gtk_show_uri_on_window(window, uri, GDK_CURRENT_TIME, &err);
        if (err) {
            g_error_free(err);
        }
    }
    return NULL;
}

static gboolean on_key_press(GtkWidget *widget, GdkEventKey *event, gpointer data) {
    WebKitWebView *webview = WEBKIT_WEB_VIEW(data);
    if (event->keyval == GDK_KEY_F5 || 
       ((event->state & GDK_CONTROL_MASK) && (event->keyval == GDK_KEY_r || event->keyval == GDK_KEY_R))) {
        webkit_web_view_reload_bypass_cache(webview);
        return TRUE;
    }
    return FALSE;
}

static void launch_jambu_window(const char *title, const char *url, const char *icon_path, int width, int height) {
    g_set_prgname("jambu-core-console");
    g_set_application_name("Jambu Core Console");

    gtk_init(NULL, NULL);

    GtkWidget *window = gtk_window_new(GTK_WINDOW_TOPLEVEL);
    gtk_window_set_default_size(GTK_WINDOW(window), width, height);
    gtk_window_set_title(GTK_WINDOW(window), title);
    gtk_window_set_position(GTK_WINDOW(window), GTK_WIN_POS_CENTER);

    // Fundo escuro para eliminar qualquer flash branco na inicialização
    GdkRGBA bg_color;
    gdk_rgba_parse(&bg_color, "#0c0906");

    if (icon_path && strlen(icon_path) > 0) {
        GError *err = NULL;
        gtk_window_set_icon_from_file(GTK_WINDOW(window), icon_path, &err);
    }

    g_signal_connect(window, "destroy", G_CALLBACK(destroy_window), NULL);

    GtkWidget *webview = webkit_web_view_new();
    webkit_web_view_set_background_color(WEBKIT_WEB_VIEW(webview), &bg_color);
    gtk_container_add(GTK_CONTAINER(window), webview);
    g_signal_connect(window, "key-press-event", G_CALLBACK(on_key_press), webview);
    g_signal_connect(webview, "decide-policy", G_CALLBACK(on_decide_policy), window);
    g_signal_connect(webview, "create", G_CALLBACK(on_create_webview), window);

    WebKitSettings *settings = webkit_web_view_get_settings(WEBKIT_WEB_VIEW(webview));
    webkit_settings_set_enable_developer_extras(settings, TRUE);
    webkit_settings_set_enable_webgl(settings, TRUE);
    webkit_settings_set_enable_javascript(settings, TRUE);
    webkit_settings_set_enable_smooth_scrolling(settings, TRUE);

    WebKitWebContext *context = webkit_web_context_get_default();
    webkit_web_context_set_cache_model(context, WEBKIT_CACHE_MODEL_DOCUMENT_VIEWER);

    webkit_web_view_load_uri(WEBKIT_WEB_VIEW(webview), url);

    gtk_widget_show_all(window);
    gtk_main();
}
*/
import "C"
import (
	"fmt"
	"net/http"
	"os/exec"
	"time"
	"unsafe"
)

func ensureServerRunning() {
	client := http.Client{Timeout: 500 * time.Millisecond}
	resp, err := client.Get("http://localhost:8090/healthz")
	if err == nil && resp.StatusCode == http.StatusOK {
		resp.Body.Close()
		return
	}

	// Inicia o backend se necessário
	fmt.Println("⚡ [JAMBU CORE DESKTOP] Iniciando backend jambu-core-console via systemd user...")
	_ = exec.Command("systemctl", "--user", "start", "jambu-core-console").Run()

	// Aguarda subir
	for i := 0; i < 20; i++ {
		time.Sleep(100 * time.Millisecond)
		resp, err = client.Get("http://localhost:8090/healthz")
		if err == nil {
			resp.Body.Close()
			return
		}
	}
}

func main() {
	ensureServerRunning()

	url := C.CString("http://localhost:8090")
	defer C.free(unsafe.Pointer(url))

	title := C.CString("Jambu Core Console — Governança & Squad")
	defer C.free(unsafe.Pointer(title))

	icon := C.CString("/home/lucivaldo-junior/Documentos/GitHub/projetos/jambu-core/docs/assets/jambu_core_logo.jpg")
	defer C.free(unsafe.Pointer(icon))

	C.launch_jambu_window(title, url, icon, 1360, 840)
}
