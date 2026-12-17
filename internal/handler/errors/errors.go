package errors

import (
	"html/template"
	"net/http"
	"time"
)

// NotFoundHandler serves a Win95 BSOD 404 page
func NotFoundHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(http.StatusNotFound)
	t := template.Must(template.New("bsod404").Parse(bsodTmpl))
	_ = t.Execute(w, bsodData{
		Code:    "0x00000404",
		Message: "PAGE_NOT_FOUND",
		Details: "*** STOP: 0x00000404 (0x00000000, 0xC0000034, 0x00000000, 0x00000000)\n\nThe requested page does not exist in the BulBaHunt 95 filesystem.\n\nURL: " + r.URL.Path,
		Time:    time.Now().Format("15:04:05"),
	})
}

// InternalErrorHandler serves a Win95 BSOD 500 page
func InternalErrorHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(http.StatusInternalServerError)
	t := template.Must(template.New("bsod500").Parse(bsodTmpl))
	_ = t.Execute(w, bsodData{
		Code:    "0x0000001E",
		Message: "KMODE_EXCEPTION_NOT_HANDLED",
		Details: "*** STOP: 0x0000001E (0xC0000005, 0xFDE38AF9, 0x00000000, 0x7FC832BC)\n\nAn internal server error has occurred in BulBaHunt 95.\n\nThe system has been shut down to prevent damage to your computer.",
		Time:    time.Now().Format("15:04:05"),
	})
}

type bsodData struct {
	Code    string
	Message string
	Details string
	Time    string
}

const bsodTmpl = `<!DOCTYPE html>
<html lang="ru">
<head>
<meta charset="UTF-8">
<meta name="viewport" content="width=device-width, initial-scale=1.0">
<title>BulBaHunt 95 - {{.Message}}</title>
<script src="/static/js/i18n.js"></script>
<style>
  * { margin: 0; padding: 0; box-sizing: border-box; }
  html, body {
    width: 100%; height: 100%;
    background-color: #0000AA;
    color: #FFFFFF;
    font-family: 'Courier New', Courier, monospace;
    font-size: 16px;
    line-height: 1.6;
    cursor: default;
    user-select: none;
  }
  .bsod-wrapper {
    display: flex;
    align-items: center;
    justify-content: center;
    min-height: 100vh;
    padding: 20px;
  }
  .bsod-box {
    max-width: 720px;
    width: 100%;
  }
  .bsod-header {
    background-color: #AAAAAA;
    color: #0000AA;
    text-align: center;
    padding: 2px 8px;
    font-weight: bold;
    margin-bottom: 24px;
    display: inline-block;
  }
  .bsod-title {
    margin-bottom: 24px;
    font-size: 18px;
    font-weight: bold;
  }
  .bsod-body {
    margin-bottom: 24px;
    white-space: pre-wrap;
    word-break: break-word;
  }
  .bsod-actions {
    margin-bottom: 24px;
  }
  .bsod-actions p {
    margin-bottom: 8px;
  }
  .bsod-continue {
    margin-top: 32px;
    font-weight: bold;
  }
  .blink-cursor {
    display: inline-block;
    width: 10px;
    height: 18px;
    background-color: #FFFFFF;
    vertical-align: middle;
    animation: blink 1s step-end infinite;
  }
  @keyframes blink {
    0%, 100% { opacity: 1; }
    50%       { opacity: 0; }
  }
  .bsod-hint {
    margin-top: 20px;
    color: #CCCCCC;
    font-size: 13px;
  }
  .bsod-footer {
    margin-top: 40px;
    color: #7777AA;
    font-size: 11px;
    text-align: right;
  }
  .bsod-time {
    margin-top: 8px;
    color: #AAAACC;
    font-size: 12px;
  }
</style>
</head>
<body>
<div class="bsod-wrapper">
  <div class="bsod-box">

    <div class="bsod-header">Windows</div>

    <div class="bsod-title">
      A fatal exception <strong>{{.Code}}</strong> has occurred at 0028:C0011E36 in VXD BulBaHunt(01) +<br>
      00010E36. The current application will be terminated.
    </div>

    <div class="bsod-body">{{.Details}}</div>

    <div class="bsod-actions">
      <p>*  Press any key to terminate the current application.</p>
      <p>*  Press CTRL+ALT+DEL again to restart your computer. You will<br>
         &nbsp;&nbsp; lose any unsaved information in all applications.</p>
    </div>

    <div class="bsod-continue">
      Press any key to continue <span class="blink-cursor"></span>
    </div>

    <div class="bsod-hint">
      Нажмите любую клавишу или кликните для возврата на рабочий стол BulBaHunt 95
    </div>

    <div class="bsod-time">System time: {{.Time}}</div>

    <!-- Win95 Easter egg -->
    <div class="bsod-footer">BulBaHunt 95 v4.0 Build 950 (C) 1995-2026 Агентство</div>

  </div>
</div>
<script>
  window.addEventListener('keydown', function() { window.location.href = '/'; });
  document.addEventListener('click',  function() { window.location.href = '/'; });
</script>
</body>
</html>`
