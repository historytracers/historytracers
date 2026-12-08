//go:build !windows

// SPDX-License-Identifier: GPL-3.0-or-later
package main

/*
#cgo linux openbsd freebsd netbsd pkg-config: gtk+-3.0 webkit2gtk-4.1 gtk+-unix-print-3.0
#cgo darwin LDFLAGS: -framework Cocoa

#if defined(__APPLE__)
#include <Cocoa/Cocoa.h>
static void bringWindowToFront(void *w) {
    [(NSWindow*)w makeKeyAndOrderFront:nil];
}
static void setWindowIcon(void *w, const char *path) {
    NSAutoreleasePool *pool = [[NSAutoreleasePool alloc] init];
    NSString *nsPath = [NSString stringWithUTF8String:path];
    NSImage *img = [[NSImage alloc] initWithContentsOfFile:nsPath];
    if (img) {
        [NSApp setApplicationIconImage:img];
        if (w) [(NSWindow*)w setContentView:[(NSWindow*)w contentView]];
    }
    [pool release];
}
static int ht_pdf_supported(void) { return 0; }
static char *ht_pdf_save(void *parent, const char *html, const char *base_uri, const char *default_name) {
    (void)parent; (void)html; (void)base_uri; (void)default_name;
    return NULL;
}
#else
#include <gtk/gtk.h>
#include <gtk/gtkunixprint.h>
#include <webkit2/webkit2.h>
static void bringWindowToFront(void *w) {
    if (w) gtk_window_present(GTK_WINDOW(w));
}
static void setWindowIcon(void *w, const char *path) {
    if (!w || !path) return;
    GError *err = NULL;
    gtk_window_set_icon_from_file(GTK_WINDOW(w), path, &err);
    if (err) g_error_free(err);
}

typedef struct {
    GtkWidget *window;
    WebKitWebView *view;
    WebKitPrintOperation *operation;
    gchar *path;
    gchar *printer;
    gboolean done;
    gboolean ok;
    gboolean timed_out;
} HTPdfJob;

static void htPDFFinish(HTPdfJob *job, gboolean ok) {
    if (job->done) return;
    job->done = TRUE;
    job->ok = ok;
    gtk_main_quit();
}

static void htPDFOnFinished(WebKitPrintOperation *operation, gpointer data) {
    (void)operation;
    htPDFFinish((HTPdfJob *)data, TRUE);
}

static void htPDFOnFailed(WebKitPrintOperation *operation, GError *error, gpointer data) {
    (void)operation; (void)error;
    htPDFFinish((HTPdfJob *)data, FALSE);
}

static gboolean htPDFOnTimeout(gpointer data) {
    HTPdfJob *job = (HTPdfJob *)data;
    job->timed_out = TRUE;
    htPDFFinish(job, FALSE);
    return G_SOURCE_REMOVE;
}

static void htPDFOnLoad(WebKitWebView *view, WebKitLoadEvent event, gpointer data) {
    HTPdfJob *job = (HTPdfJob *)data;
    WebKitPrintOperation *operation;
    GtkPrintSettings *settings;
    gchar *uri;
    if (event != WEBKIT_LOAD_FINISHED) return;
    g_signal_handlers_disconnect_by_func(view, G_CALLBACK(htPDFOnLoad), job);
    // WebKit emits LOAD_FINISHED after load-failed too; the job has already
    // been reported as failed then, so do not start printing it.
    if (job->done) return;
    operation = webkit_print_operation_new(view);
    if (!operation) {
        htPDFFinish(job, FALSE);
        return;
    }
    job->operation = operation;
    settings = gtk_print_settings_new();
    if (job->printer) gtk_print_settings_set_printer(settings, job->printer);
    gtk_print_settings_set(settings, GTK_PRINT_SETTINGS_OUTPUT_FILE_FORMAT, "pdf");
    uri = g_filename_to_uri(job->path, NULL, NULL);
    if (uri) {
        gtk_print_settings_set(settings, GTK_PRINT_SETTINGS_OUTPUT_URI, uri);
        g_free(uri);
    }
    webkit_print_operation_set_print_settings(operation, settings);
    g_object_unref(settings);
    g_signal_connect(operation, "finished", G_CALLBACK(htPDFOnFinished), job);
    g_signal_connect(operation, "failed", G_CALLBACK(htPDFOnFailed), job);
    webkit_print_operation_print(operation);
}

static gboolean htPDFOnLoadFailed(WebKitWebView *view, WebKitLoadEvent event, gchar *uri, GError *error, gpointer data) {
    (void)view; (void)event; (void)uri; (void)error;
    htPDFFinish((HTPdfJob *)data, FALSE);
    return TRUE;
}

typedef struct { gchar *name; } HTPdfPrinter;

static gboolean htPDFFindFilePrinter(GtkPrinter *printer, gpointer data) {
    HTPdfPrinter *result = (HTPdfPrinter *)data;
    if (gtk_printer_is_virtual(printer) && gtk_printer_accepts_pdf(printer)) {
        result->name = g_strdup(gtk_printer_get_name(printer));
        return TRUE;
    }
    return FALSE;
}

static gchar *htPDFFilePrinterName(void) {
    HTPdfPrinter result = {0};
    gtk_enumerate_printers(htPDFFindFilePrinter, &result, NULL, TRUE);
    if (!result.name) result.name = g_strdup("Print to File");
    return result.name;
}

static gboolean htPDFHasPDFSuffix(const gchar *name) {
    gsize len;
    if (!name) return FALSE;
    len = strlen(name);
    return len >= 4 && g_ascii_strcasecmp(name + len - 4, ".pdf") == 0;
}

static gchar *htPDFChoosePath(void *parent, const gchar *default_name) {
    GtkWidget *dialog;
    GtkFileFilter *filter;
    const gchar *dir;
    gchar *path = NULL;
    dialog = gtk_file_chooser_dialog_new("Save as PDF",
        parent ? GTK_WINDOW(parent) : NULL,
        GTK_FILE_CHOOSER_ACTION_SAVE,
        "Cancel", GTK_RESPONSE_CANCEL,
        "Save", GTK_RESPONSE_ACCEPT,
        NULL);
    gtk_file_chooser_set_do_overwrite_confirmation(GTK_FILE_CHOOSER(dialog), TRUE);
    gtk_file_chooser_set_current_name(GTK_FILE_CHOOSER(dialog), default_name ? default_name : "document.pdf");
    filter = gtk_file_filter_new();
    gtk_file_filter_set_name(filter, "PDF files");
    gtk_file_filter_add_pattern(filter, "*.pdf");
    gtk_file_chooser_add_filter(GTK_FILE_CHOOSER(dialog), filter);
    dir = g_get_user_special_dir(G_USER_DIRECTORY_DOCUMENTS);
    if (!dir) dir = g_get_user_special_dir(G_USER_DIRECTORY_DOWNLOAD);
    if (!dir) dir = g_get_home_dir();
    if (dir && *dir) gtk_file_chooser_set_current_folder(GTK_FILE_CHOOSER(dialog), dir);
    if (gtk_dialog_run(GTK_DIALOG(dialog)) == GTK_RESPONSE_ACCEPT) {
        path = gtk_file_chooser_get_filename(GTK_FILE_CHOOSER(dialog));
    }
    gtk_widget_destroy(dialog);
    if (path && !htPDFHasPDFSuffix(path)) {
        gchar *with_suffix = g_strconcat(path, ".pdf", NULL);
        g_free(path);
        path = with_suffix;
        // The file chooser only confirmed the name before the suffix was
        // appended, so confirm the final PDF destination as well.
        if (g_file_test(path, G_FILE_TEST_EXISTS)) {
            gint response;
            GtkWidget *confirm = gtk_message_dialog_new(
                parent ? GTK_WINDOW(parent) : NULL,
                GTK_DIALOG_MODAL | GTK_DIALOG_DESTROY_WITH_PARENT,
                GTK_MESSAGE_QUESTION, GTK_BUTTONS_NONE,
                "Replace \"%s\"?", path);
            gtk_message_dialog_format_secondary_text(GTK_MESSAGE_DIALOG(confirm),
                "A file with this name already exists. Do you want to replace it?");
            gtk_dialog_add_button(GTK_DIALOG(confirm), "Cancel", GTK_RESPONSE_CANCEL);
            gtk_dialog_add_button(GTK_DIALOG(confirm), "Replace", GTK_RESPONSE_ACCEPT);
            response = gtk_dialog_run(GTK_DIALOG(confirm));
            gtk_widget_destroy(confirm);
            if (response != GTK_RESPONSE_ACCEPT) {
                g_free(path);
                path = NULL;
            }
        }
    }
    return path;
}

static int ht_pdf_supported(void) { return 1; }

static char *ht_pdf_save(void *parent, const char *html, const char *base_uri, const char *default_name) {
    HTPdfJob job = {0};
    WebKitSettings *web_settings;
    GtkWidget *scroll;
    GtkWidget *view;
    guint timeout_id;
    gchar *result;

    job.path = htPDFChoosePath(parent, default_name);
    if (!job.path) return NULL;

    job.printer = htPDFFilePrinterName();
    job.window = gtk_offscreen_window_new();
    gtk_window_set_default_size(GTK_WINDOW(job.window), 1024, 1400);
    scroll = gtk_scrolled_window_new(NULL, NULL);
    web_settings = webkit_settings_new();
    webkit_settings_set_enable_javascript(web_settings, FALSE);
    view = webkit_web_view_new_with_settings(web_settings);
    g_object_unref(web_settings);
    job.view = WEBKIT_WEB_VIEW(view);
    gtk_container_add(GTK_CONTAINER(scroll), view);
    gtk_container_add(GTK_CONTAINER(job.window), scroll);
    gtk_widget_show_all(job.window);

    g_signal_connect(view, "load-changed", G_CALLBACK(htPDFOnLoad), &job);
    g_signal_connect(view, "load-failed", G_CALLBACK(htPDFOnLoadFailed), &job);
    timeout_id = g_timeout_add_seconds(60, htPDFOnTimeout, &job);
    webkit_web_view_load_html(job.view, html, base_uri);
    gtk_main();
    if (!job.timed_out) g_source_remove(timeout_id);

    if (job.operation) {
        g_signal_handlers_disconnect_by_data(job.operation, &job);
        g_object_unref(job.operation);
        job.operation = NULL;
    }
    gtk_widget_destroy(job.window);
    g_free(job.printer);
    result = g_strdup(job.done && job.ok ? job.path : "");
    g_free(job.path);
    return result;
}
#endif
*/
import "C"

import (
	"os"
	"path/filepath"
	"unsafe"

	"github.com/webview/webview_go"
)

func hideConsole() {}

// savePDFFile renders html in an off-screen WebKit view and writes it to a
// user-chosen PDF file. It returns "cancel" when the save dialog is dismissed,
// "unsupported" when the platform has no direct PDF export, "error:<msg>" on
// failure and "ok:<path>" on success.
func savePDFFile(parent unsafe.Pointer, html, title, base string) string {
	if C.ht_pdf_supported() == 0 {
		return "unsupported"
	}
	chtml := C.CString(html)
	defer C.free(unsafe.Pointer(chtml))
	cbase := C.CString(base)
	defer C.free(unsafe.Pointer(cbase))
	cname := C.CString(pdfDefaultName(title))
	defer C.free(unsafe.Pointer(cname))
	saved := C.ht_pdf_save(parent, chtml, cbase, cname)
	if saved == nil {
		return "cancel"
	}
	defer C.free(unsafe.Pointer(saved))
	result := C.GoString(saved)
	if result == "" {
		return "error:could not create the PDF file"
	}
	return "ok:" + result
}

func runWindow() {
	w := webview.New(true)
	defer w.Destroy()
	w.SetTitle("HistoryTracers Viewer")
	w.SetSize(1280, 800, webview.HintNone)
	pngPath, _ := writeTempIcon()
	if pngPath != "" {
		cpath := C.CString(pngPath)
		C.setWindowIcon(w.Window(), cpath)
		C.free(unsafe.Pointer(cpath))
		_ = os.RemoveAll(filepath.Dir(pngPath))
	}

	w.Init(addressBarJS)
	w.Bind("closeWindow", func() {
		w.Terminate()
	})
	w.Bind("htSavePdf", func(html, title, base string) string {
		return savePDFFile(w.Window(), html, title, base)
	})

	if _, err := os.Stat(filepath.Join(contentDir, "index.html")); os.IsNotExist(err) {
		w.SetHtml(welcomePage)
		C.bringWindowToFront(w.Window())
		w.Run()
		return
	}

	w.Navigate(pageURL)
	C.bringWindowToFront(w.Window())
	w.Run()
}
