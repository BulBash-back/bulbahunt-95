package auth

import (
	"html/template"
	"net/http"
	"strings"

	"recruitment-agency/internal/middleware"
	"recruitment-agency/internal/model"
	"recruitment-agency/internal/service"
)

type Handler struct {
	authService *service.AuthService
}

func New(authService *service.AuthService) *Handler {
	return &Handler{authService: authService}
}

func (h *Handler) Home(w http.ResponseWriter, r *http.Request) {
	session := middleware.GetSession(r)
	if session != nil {
		switch session.Role {
		case model.RoleAdmin:
			http.Redirect(w, r, "/admin", http.StatusSeeOther)
		case model.RoleRecruiter:
			http.Redirect(w, r, "/recruiter/dashboard", http.StatusSeeOther)
		case model.RoleEmployer:
			http.Redirect(w, r, "/employer/dashboard", http.StatusSeeOther)
		case model.RoleCandidate:
			http.Redirect(w, r, "/candidate/dashboard", http.StatusSeeOther)
		}
		return
	}
	http.Redirect(w, r, "/login", http.StatusSeeOther)
}

func (h *Handler) LoginPage(w http.ResponseWriter, r *http.Request) {
	renderLogin(w, "", "")
}

func (h *Handler) Login(w http.ResponseWriter, r *http.Request) {
	email := strings.TrimSpace(r.FormValue("email"))
	password := r.FormValue("password")

	token, sessData, err := h.authService.Login(r.Context(), email, password)
	if err != nil {
		renderLogin(w, email, err.Error())
		return
	}

	http.SetCookie(w, &http.Cookie{
		Name:     "session_token",
		Value:    token,
		Path:     "/",
		HttpOnly: true,
		MaxAge:   86400,
	})

	switch sessData.Role {
	case model.RoleAdmin:
		http.Redirect(w, r, "/admin", http.StatusSeeOther)
	case model.RoleRecruiter:
		http.Redirect(w, r, "/recruiter/dashboard", http.StatusSeeOther)
	case model.RoleEmployer:
		http.Redirect(w, r, "/employer/dashboard", http.StatusSeeOther)
	case model.RoleCandidate:
		http.Redirect(w, r, "/candidate/dashboard", http.StatusSeeOther)
	default:
		http.Redirect(w, r, "/", http.StatusSeeOther)
	}
}

func (h *Handler) RegisterPage(w http.ResponseWriter, r *http.Request) {
	renderRegister(w, "", "", "candidate", "")
}

func (h *Handler) Register(w http.ResponseWriter, r *http.Request) {
	accountType := r.FormValue("account_type")
	if accountType == "" {
		accountType = "candidate"
	}
	email := strings.TrimSpace(r.FormValue("email"))
	password := r.FormValue("password")

	var token string
	var sessData *model.SessionData
	var err error

	if accountType == "employer" {
		companyName := strings.TrimSpace(r.FormValue("company_name"))
		contactPerson := strings.TrimSpace(r.FormValue("contact_person"))
		phone := strings.TrimSpace(r.FormValue("phone"))
		inn := strings.TrimSpace(r.FormValue("inn"))
		token, sessData, err = h.authService.RegisterEmployer(r.Context(), email, password, companyName, contactPerson, phone, inn)
		if err != nil {
			renderRegister(w, email, companyName, "employer", err.Error())
			return
		}
	} else {
		firstName := strings.TrimSpace(r.FormValue("first_name"))
		lastName := strings.TrimSpace(r.FormValue("last_name"))
		token, sessData, err = h.authService.RegisterCandidate(r.Context(), email, password, firstName, lastName)
		if err != nil {
			renderRegister(w, email, firstName, "candidate", err.Error())
			return
		}
	}

	http.SetCookie(w, &http.Cookie{
		Name:     "session_token",
		Value:    token,
		Path:     "/",
		HttpOnly: true,
		MaxAge:   86400,
	})

	if sessData.Role == model.RoleEmployer {
		http.Redirect(w, r, "/employer/dashboard", http.StatusSeeOther)
	} else {
		http.Redirect(w, r, "/candidate/dashboard", http.StatusSeeOther)
	}
}

func (h *Handler) Logout(w http.ResponseWriter, r *http.Request) {
	if cookie, err := r.Cookie("session_token"); err == nil {
		_ = h.authService.Logout(r.Context(), cookie.Value)
	}
	http.SetCookie(w, &http.Cookie{
		Name:     "session_token",
		Value:    "",
		Path:     "/",
		MaxAge:   -1,
		HttpOnly: true,
	})
	http.Redirect(w, r, "/login", http.StatusSeeOther)
}

func renderLogin(w http.ResponseWriter, email, errMsg string) {
	t := template.Must(template.New("login").Parse(loginTmpl))
	_ = t.Execute(w, map[string]any{"Email": email, "Error": errMsg})
}

func renderRegister(w http.ResponseWriter, email, name, accountType, errMsg string) {
	t := template.Must(template.New("reg").Parse(registerTmpl))
	_ = t.Execute(w, map[string]any{
		"Email":       email,
		"Name":        name,
		"AccountType": accountType,
		"Error":       errMsg,
	})
}

const loginTmpl = `<!DOCTYPE html>
<html lang="ru">
<head>
  <meta charset="utf-8"/>
  <meta name="viewport" content="width=device-width, initial-scale=1.0"/>
  <title>LOGIN.EXE — Авторизация пользователя [BulBaHunt 95]</title>
  <!-- Tailwind CSS v3 -->
  <script src="https://cdn.tailwindcss.com?plugins=forms,container-queries"></script>
  <script src="/static/js/i18n.js"></script>
  <!-- Google Fonts -->
  <link rel="preconnect" href="https://fonts.googleapis.com"/>
  <link rel="preconnect" href="https://fonts.gstatic.com" crossorigin=""/>
  <link href="https://fonts.googleapis.com/css2?family=Arimo:wght@400;700&family=Share+Tech+Mono&family=VT323&display=swap" rel="stylesheet"/>
  <style>
    * { box-sizing: border-box; }
    :root {
      --win-desktop-bg: #008080;
      --win-chassis-bg: #c0c0c0;
      --win-surface-bg: #ffffff;
      --win-text-color: #000000;
      --win-text-muted: #555555;
      --win-accent-color: #000080;
      --win-titlebar-bg: linear-gradient(90deg, #000080 0%, #1084d0 100%);
      --win-titlebar-text: #ffffff;
      --win-bevel-light: #ffffff;
      --win-bevel-highlight: #dfdfdf;
      --win-bevel-shadow: #808080;
      --win-bevel-dark: #000000;
      --win-sunken-bg: #ffffff;
    }

    body {
      background-color: var(--win-desktop-bg, #008080);
      color: var(--win-text-color, #000);
      font-family: 'Arimo', Tahoma, 'MS Sans Serif', sans-serif;
      user-select: none;
      transition: background-color 0.25s ease;
    }

    /* Windows 95 3D Raised Box */
    .win-raised {
      background-color: var(--win-chassis-bg, #c0c0c0);
      border-top: 2px solid var(--win-bevel-light, #ffffff);
      border-left: 2px solid var(--win-bevel-light, #ffffff);
      border-right: 2px solid var(--win-bevel-dark, #000000);
      border-bottom: 2px solid var(--win-bevel-dark, #000000);
      box-shadow: inset -1px -1px var(--win-bevel-shadow, #808080), inset 1px 1px var(--win-bevel-highlight, #dfdfdf);
    }

    /* Windows 95 3D Sunken Box */
    .win-sunken {
      background-color: var(--win-surface-bg, #ffffff);
      border-top: 2px solid var(--win-bevel-shadow, #808080);
      border-left: 2px solid var(--win-bevel-shadow, #808080);
      border-right: 2px solid var(--win-bevel-light, #ffffff);
      border-bottom: 2px solid var(--win-bevel-light, #ffffff);
      box-shadow: inset 1px 1px var(--win-bevel-dark, #000000), inset -1px -1px var(--win-bevel-highlight, #dfdfdf);
    }

    .win-status-sunken {
      background-color: var(--win-chassis-bg, #c0c0c0);
      border-top: 1px solid var(--win-bevel-shadow, #808080);
      border-left: 1px solid var(--win-bevel-shadow, #808080);
      border-right: 1px solid var(--win-bevel-light, #ffffff);
      border-bottom: 1px solid var(--win-bevel-light, #ffffff);
    }

    .win-btn {
      background-color: var(--win-chassis-bg, #c0c0c0);
      color: var(--win-text-color, #000000);
      border-top: 2px solid var(--win-bevel-light, #ffffff);
      border-left: 2px solid var(--win-bevel-light, #ffffff);
      border-right: 2px solid var(--win-bevel-dark, #000000);
      border-bottom: 2px solid var(--win-bevel-dark, #000000);
      box-shadow: inset -1px -1px var(--win-bevel-shadow, #808080), inset 1px 1px var(--win-bevel-light, #ffffff);
      outline: none;
      cursor: pointer;
      font-size: 12px;
      font-family: inherit;
    }

    .win-btn:active, .win-btn-pressed {
      border-top: 2px solid var(--win-bevel-dark, #000000);
      border-left: 2px solid var(--win-bevel-dark, #000000);
      border-right: 2px solid var(--win-bevel-light, #ffffff);
      border-bottom: 2px solid var(--win-bevel-light, #ffffff);
      box-shadow: inset 1px 1px var(--win-bevel-shadow, #808080);
      padding-top: 2px;
      padding-left: 2px;
    }

    .win-btn-default {
      outline: 1px solid var(--win-bevel-dark, #000000);
      outline-offset: -1px;
    }

    .win-window {
      background-color: var(--win-chassis-bg, #c0c0c0);
      color: var(--win-text-color, #000);
      border-top: 2px solid var(--win-bevel-light, #ffffff);
      border-left: 2px solid var(--win-bevel-light, #ffffff);
      border-right: 2px solid var(--win-bevel-dark, #000000);
      border-bottom: 2px solid var(--win-bevel-dark, #000000);
      box-shadow: inset -2px -2px var(--win-bevel-shadow, #808080), inset 2px 2px var(--win-bevel-highlight, #dfdfdf), 8px 8px 24px rgba(0, 0, 0, 0.65);
    }

    .win-titlebar {
      background: var(--win-titlebar-bg, linear-gradient(90deg, #000080 0%, #1084d0 100%));
      color: var(--win-titlebar-text, #ffffff);
      padding: 3px 6px;
      font-weight: bold;
    }

    .win-groupbox {
      border: 2px groove var(--win-bevel-light, #ffffff);
    }

    /* Subtle CRT Scanline overlay */
    .crt-overlay {
      background: linear-gradient(
        rgba(18, 16, 16, 0) 50%, 
        rgba(0, 0, 0, 0.22) 50%
      ), linear-gradient(
        90deg,
        rgba(255, 0, 0, 0.025),
        rgba(0, 255, 0, 0.015),
        rgba(0, 0, 255, 0.025)
      );
      background-size: 100% 3px, 4px 100%;
      pointer-events: none;
    }
  </style>
</head>
<body class="min-h-screen relative overflow-hidden flex flex-col justify-between antialiased">

  <!-- BEGIN: 3D Perspective Cyber-Shader Canvas Layer -->
  <div class="fixed inset-0 w-full h-full -z-10 pointer-events-none" style="display:block;">
    <canvas id="shader-canvas-cyber" style="display:block;width:100%;height:100%"></canvas>
  </div>
  <!-- CRT Scanline overlay -->
  <div class="crt-overlay fixed inset-0 w-full h-full z-10 pointer-events-none opacity-60"></div>

  <!-- BEGIN: Desktop Workspace Container -->
  <main class="relative z-20 flex-1 flex items-center justify-center p-3 md:p-6">
    <div class="win-window w-full max-w-[520px] p-[3px] transition-all" id="login-window">
      
      <!-- Titlebar -->
      <header class="win-titlebar flex items-center justify-between select-none">
        <div class="flex items-center space-x-1.5 overflow-hidden">
          <svg class="w-4 h-4 shrink-0" fill="currentColor" viewBox="0 0 16 16">
            <path d="M0 8a4 4 0 1 1 7.2 2.4L11 14h2v2h2v-2h1v-2h-5.6L6.4 8.8A4 4 0 0 1 0 8zm4-2a2 2 0 1 0 0 4 2 2 0 0 0 0-4z" fill="#fcd34d"></path>
            <path d="M12 11h2v2h-2z" fill="#ffffff"></path>
          </svg>
          <h1 class="text-xs md:text-sm font-bold tracking-tight whitespace-nowrap truncate">
            LOGIN.EXE — Авторизация пользователя [BulBaHunt 95]
          </h1>
        </div>
        <div class="flex items-center space-x-1 shrink-0 ml-2">
          <button type="button" aria-label="Minimize" class="win-btn w-4 h-4 text-[10px] leading-none flex items-center justify-center font-bold">_</button>
          <button type="button" aria-label="Maximize" class="win-btn w-4 h-4 text-[10px] leading-none flex items-center justify-center font-bold">□</button>
          <button type="button" aria-label="Close" class="win-btn w-4 h-4 text-[10px] leading-none flex items-center justify-center font-bold hover:bg-red-600 hover:text-white" onclick="document.getElementById('auth-form').reset()">✕</button>
        </div>
      </header>

      <!-- Content Body -->
      <section class="p-3 md:p-4 space-y-3.5 text-xs">
        
        <!-- Header Info Banner -->
        <div class="flex items-center space-x-3.5 pb-1">
          <div class="w-11 h-11 shrink-0 p-1.5 flex items-center justify-center border border-black shadow-[inset_1px_1px_#ffffff]" style="background-color: var(--win-accent-color, #000080);">
            <svg class="w-8 h-8 text-white" fill="none" stroke="currentColor" stroke-linecap="square" stroke-width="2" viewBox="0 0 24 24">
              <rect fill="currentColor" height="16" rx="1" width="18" x="3" y="4" opacity="0.3"></rect>
              <circle cx="12" cy="10" fill="#ffffff" r="3"></circle>
              <path d="M7 17c0-2.5 3-3.5 5-3.5s5 1 5 3.5" fill="#ffffff"></path>
              <line stroke="#fcd34d" stroke-width="2" x1="9" x2="15" y1="2" y2="2"></line>
            </svg>
          </div>
          <div>
            <h2 class="font-bold text-sm md:text-base leading-snug tracking-tight" style="color: var(--win-accent-color, #000080);">
              BulBaHunt 95 Workstation
            </h2>
            <p class="text-gray-600 text-xs" style="color: var(--win-text-muted, #555);">
              Введите учетные данные для авторизации в системе
            </p>
          </div>
        </div>

        <div class="w-full border-t border-gray-400 border-b border-white"></div>

        <!-- Server Error Alert -->
        {{if .Error}}
        <div class="win-sunken p-2.5 bg-red-50 border-l-4 border-red-600 flex items-center space-x-2 text-red-700">
          <span class="text-base">⚠️</span>
          <div>
            <div class="font-bold">ОШИБКА АВТОРИЗАЦИИ</div>
            <div class="text-[11px]">{{.Error}}</div>
          </div>
        </div>
        {{end}}

        <!-- Authentication Form -->
        <form class="space-y-3" id="auth-form" method="POST" action="/login">
          <div class="space-y-1">
            <label class="block font-bold text-xs" for="input-email">
              Email пользователя:
            </label>
            <div class="win-sunken px-2 py-1 flex items-center">
              <input class="w-full bg-transparent border-0 p-0 text-xs font-mono focus:ring-0 outline-none" style="color: var(--win-text-color, #000);" id="input-email" name="email" placeholder="user@agency.ru" required type="email" value="{{.Email}}"/>
            </div>
          </div>

          <div class="space-y-1">
            <label class="block font-bold text-xs" for="input-password">
              Пароль доступа:
            </label>
            <div class="win-sunken px-2 py-1 flex items-center">
              <input class="w-full bg-transparent border-0 p-0 text-xs font-mono tracking-widest focus:ring-0 outline-none" style="color: var(--win-text-color, #000);" id="input-password" name="password" placeholder="••••••••" required type="password" value=""/>
            </div>
          </div>

          <div class="flex items-center justify-between pt-1 gap-2">
            <a href="/register" class="win-btn px-3 py-1.5 text-xs inline-block text-center no-underline hover:brightness-105 active:translate-y-[1px]">
              Мастер регистрации...
            </a>
            <button class="win-btn win-btn-default px-6 py-1.5 font-bold text-xs shadow hover:brightness-105 active:translate-y-[1px]" id="btn-login-ok" type="submit">
              [ OK ] Вход
            </button>
          </div>
        </form>

        <!-- Quick Demo Profiles -->
        <fieldset class="win-groupbox p-2.5 mt-2 relative">
          <legend class="px-1 text-xs font-bold" style="color: var(--win-accent-color, #000080);">
            C:\README.TXT — Тестовые профили для демонстрации:
          </legend>
          <div class="grid grid-cols-1 sm:grid-cols-2 gap-1.5 mt-1">
            <button type="button" class="win-btn px-2 py-1.5 flex items-center space-x-1.5 text-left text-xs truncate hover:brightness-105" onclick="fillProfile('admin@agency.ru', 'password123', 'АДМИНИСТРАТОР')" title="Быстрый вход">
              <span>👑</span>
              <span class="font-bold truncate">Администратор</span>
            </button>
            <button type="button" class="win-btn px-2 py-1.5 flex items-center space-x-1.5 text-left text-xs truncate hover:brightness-105" onclick="fillProfile('recruiter1@agency.ru', 'password123', 'РЕКРУТЕР')" title="Быстрый вход">
              <span>🔍</span>
              <span class="font-bold truncate">Рекрутер (Анна)</span>
            </button>
            <button type="button" class="win-btn px-2 py-1.5 flex items-center space-x-1.5 text-left text-xs truncate hover:brightness-105" onclick="fillProfile('hr@techcorp.ru', 'password123', 'ТЕХКОРП')" title="Быстрый вход">
              <span>🏢</span>
              <span class="font-bold truncate">Компания (ТехКорп)</span>
            </button>
            <button type="button" class="win-btn px-2 py-1.5 flex items-center space-x-1.5 text-left text-xs truncate hover:brightness-105" onclick="fillProfile('ivan@mail.ru', 'password123', 'СОИСКАТЕЛЬ')" title="Быстрый вход">
              <span>👤</span>
              <span class="font-bold truncate">Соискатель (Иван)</span>
            </button>
          </div>
          <p class="text-[11px] text-center mt-2 font-mono" style="color: var(--win-text-muted, #555);">
            Пароль для всех: <span class="font-bold text-black" style="color: var(--win-text-color, #000);">password123</span> (подставляется в 1 клик)
          </p>
        </fieldset>

        <!-- Status Bar -->
        <footer class="win-status-sunken px-2 py-1 flex items-center justify-between text-[11px] font-mono">
          <div class="flex items-center space-x-1.5 truncate">
            <span class="w-2 h-2 rounded-none bg-green-600 inline-block shrink-0" id="status-indicator"></span>
            <span class="tracking-tighter uppercase font-bold truncate" id="status-text">
              STATUS: AWAITING_INPUT
            </span>
          </div>
          <a class="hover:underline font-bold whitespace-nowrap pl-2" style="color: var(--win-accent-color, #000080);" href="/register">
            [ Регистрация → ]
          </a>
        </footer>

      </section>
    </div>
  </main>

  <!-- BEGIN: Win95 Persistent Taskbar -->
  <footer class="relative z-30 h-8 win-raised border-t-2 flex items-center justify-between px-1 select-none font-sans" style="background-color: var(--win-chassis-bg, #c0c0c0);">
    <!-- Start Button & Active Task -->
    <div class="flex items-center space-x-1.5 h-full py-0.5">
      <button class="win-btn h-full px-2 flex items-center space-x-1.5 font-bold text-xs tracking-tight shadow" id="start-button" onclick="toggleStartMenu()" type="button">
        <div class="w-3.5 h-3.5 grid grid-cols-2 gap-[1px] p-[1px] bg-black">
          <div class="bg-[#ff0000]"></div>
          <div class="bg-[#00aa00]"></div>
          <div class="bg-[#0000ff]"></div>
          <div class="bg-[#ffff00]"></div>
        </div>
        <span>Пуск</span>
      </button>

      <div class="h-5 w-[2px] border-l border-gray-500 border-r border-white mx-0.5"></div>

      <div class="win-btn win-btn-pressed h-full px-2.5 flex items-center space-x-1.5 max-w-[170px]">
        <svg class="w-3.5 h-3.5 shrink-0" fill="currentColor" viewBox="0 0 16 16">
          <path d="M0 8a4 4 0 1 1 7.2 2.4L11 14h2v2h2v-2h1v-2h-5.6L6.4 8.8A4 4 0 0 1 0 8zm4-2a2 2 0 1 0 0 4 2 2 0 0 0 0-4z" fill="#000080"></path>
        </svg>
        <span class="font-bold text-xs truncate font-mono">LOGIN.EXE</span>
      </div>
    </div>

    <!-- Tray: Lang, Theme Switcher, Audio, Clock -->
    <div class="win-status-sunken h-full py-0.5 px-2 flex items-center space-x-2 text-xs font-mono">
      <button class="win-btn win95-lang-toggle px-1.5 py-0.5 text-[11px] font-bold" onclick="Win95I18n.toggle()" title="Сменить язык (RU / EN)" type="button">
        🌐 RU
      </button>
      <button class="win-btn px-1.5 py-0.5 text-[11px] font-bold" onclick="openThemeModal()" title="Выбор цветовой темы рабочего стола" type="button">
        🎨 Темы
      </button>
      <button class="hover:opacity-75 focus:outline-none" id="audioToggleBtn" onclick="toggleAudio()" title="Звуки системы Win95" type="button">
        🔊
      </button>
      <span class="font-bold tracking-wider" id="system-clock">16:30</span>
    </div>
  </footer>

  <!-- Start Menu Popup -->
  <div class="hidden absolute bottom-8 left-1 z-40 win-window w-56 p-[2px] shadow-2xl font-sans" id="start-menu-popup">
    <div class="flex">
      <div class="w-6 flex items-end justify-center py-2 text-white" style="background: var(--win-titlebar-bg, linear-gradient(90deg, #000080 0%, #1084d0 100%));">
        <span class="transform -rotate-90 origin-bottom font-bold text-xs tracking-widest whitespace-nowrap">
          BULBAHUNT95
        </span>
      </div>
      <div class="flex-1 py-1 text-xs" style="background-color: var(--win-chassis-bg, #c0c0c0);">
        <a class="flex items-center px-3 py-1.5 hover:bg-blue-800 hover:text-white space-x-2 no-underline text-inherit" href="/login" onclick="toggleStartMenu();">
          <span>🔑</span>
          <span>Вход в систему</span>
        </a>
        <a class="flex items-center px-3 py-1.5 hover:bg-blue-800 hover:text-white space-x-2 no-underline text-inherit" href="/register" onclick="toggleStartMenu();">
          <span>📝</span>
          <span>Регистрация профиля</span>
        </a>
        <a class="flex items-center px-3 py-1.5 hover:bg-blue-800 hover:text-white space-x-2 no-underline text-inherit" href="#" onclick="openThemeModal(); toggleStartMenu(); return false;">
          <span>🎨</span>
          <span>Сменить тему...</span>
        </a>
        <button class="w-full flex items-center px-3 py-1.5 hover:bg-blue-800 hover:text-white space-x-2 text-left" onclick="Win95I18n.toggle(); toggleStartMenu();" type="button">
          <span>🌐</span>
          <span class="win95-lang-menu-label">Язык: Русский (RU)</span>
        </button>
        <div class="border-t border-gray-500 border-b border-white my-1"></div>
        <a class="flex items-center px-3 py-1.5 hover:bg-blue-800 hover:text-white space-x-2 font-bold no-underline text-inherit" href="#" onclick="window.location.reload();">
          <span>🔌</span>
          <span>Перезагрузка...</span>
        </a>
      </div>
    </div>
  </div>

  <!-- THEMES_CONFIG.EXE Modal Dialog -->
  <div id="themeModal" class="hidden fixed inset-0 z-50 flex items-center justify-center bg-black/50 p-4">
    <div class="win-window w-full max-w-[440px] p-[3px]">
      <div class="win-titlebar flex items-center justify-between select-none">
        <div class="flex items-center space-x-1.5 truncate">
          <span>🎨</span>
          <span class="text-xs font-bold truncate">THEMES_CONFIG.EXE — Выбор темы рабочего стола</span>
        </div>
        <button type="button" class="win-btn w-4 h-4 text-[10px] leading-none flex items-center justify-center font-bold" onclick="closeThemeModal()">✕</button>
      </div>
      <div class="p-3 text-xs space-y-3">
        <p class="font-bold">Выберите цветовую схему оформления и шейдера:</p>
        <div class="grid grid-cols-1 gap-1.5">
          <button type="button" class="win-btn px-2.5 py-1.5 text-left flex items-center justify-between hover:brightness-105" onclick="applyTheme('teal')">
            <span>🌊 Authentic Teal (Стандартная Windows 95)</span>
            <span class="w-4 h-4 border border-black inline-block" style="background:#008080"></span>
          </button>
          <button type="button" class="win-btn px-2.5 py-1.5 text-left flex items-center justify-between hover:brightness-105" onclick="applyTheme('matrix')">
            <span>🟢 Matrix Terminal (Зеленый люминофор)</span>
            <span class="w-4 h-4 border border-black inline-block" style="background:#00ff41"></span>
          </button>
          <button type="button" class="win-btn px-2.5 py-1.5 text-left flex items-center justify-between hover:brightness-105" onclick="applyTheme('cyberpunk')">
            <span>🌆 Neon Cyberpunk (Синтвейв / Неон)</span>
            <span class="w-4 h-4 border border-black inline-block" style="background:#ff007f"></span>
          </button>
          <button type="button" class="win-btn px-2.5 py-1.5 text-left flex items-center justify-between hover:brightness-105" onclick="applyTheme('desert')">
            <span>🏜️ Desert 256 (Теплый песок / Винтаж)</span>
            <span class="w-4 h-4 border border-black inline-block" style="background:#8a4b22"></span>
          </button>
          <button type="button" class="win-btn px-2.5 py-1.5 text-left flex items-center justify-between hover:brightness-105" onclick="applyTheme('nt_blue')">
            <span>🔵 Windows NT Cobalt (Синий лед)</span>
            <span class="w-4 h-4 border border-black inline-block" style="background:#1e3f66"></span>
          </button>
          <button type="button" class="win-btn px-2.5 py-1.5 text-left flex items-center justify-between hover:brightness-105" onclick="applyTheme('burgundy')">
            <span>🍷 Royal Burgundy (Бордовый бархат)</span>
            <span class="w-4 h-4 border border-black inline-block" style="background:#590925"></span>
          </button>
          <button type="button" class="win-btn px-2.5 py-1.5 text-left flex items-center justify-between hover:brightness-105" onclick="applyTheme('slate')">
            <span>🌑 Dark Slate (Темный графит)</span>
            <span class="w-4 h-4 border border-black inline-block" style="background:#26282e"></span>
          </button>
        </div>
        <div class="flex justify-end pt-2">
          <button type="button" class="win-btn win-btn-default px-4 py-1 font-bold" onclick="closeThemeModal()">[ OK ] Закрыть</button>
        </div>
      </div>
    </div>
  </div>

  <!-- Sound System -->
  <script>
    var soundEnabled = localStorage.getItem('win95_sound') !== 'false';
    function updateAudioIcon() {
      var btn = document.getElementById('audioToggleBtn');
      if (btn) btn.innerText = soundEnabled ? '🔊' : '🔇';
    }
    function toggleAudio() {
      soundEnabled = !soundEnabled;
      localStorage.setItem('win95_sound', soundEnabled ? 'true' : 'false');
      updateAudioIcon();
      if (soundEnabled) playRetroSound('click');
    }
    updateAudioIcon();

    function playRetroSound(type) {
      if (!soundEnabled) return;
      try {
        var AudioCtx = window.AudioContext || window.webkitAudioContext;
        if (!AudioCtx) return;
        var ctx = new AudioCtx();
        if (ctx.state === 'suspended') ctx.resume();
        var osc = ctx.createOscillator();
        var gain = ctx.createGain();
        osc.connect(gain);
        gain.connect(ctx.destination);
        var t = ctx.currentTime;
        if (type === 'click') {
          osc.type = 'triangle';
          osc.frequency.setValueAtTime(750, t);
          osc.frequency.exponentialRampToValueAtTime(320, t + 0.04);
          gain.gain.setValueAtTime(0.12, t);
          gain.gain.exponentialRampToValueAtTime(0.001, t + 0.04);
          osc.start(t);
          osc.stop(t + 0.05);
        } else if (type === 'chord') {
          osc.type = 'square';
          osc.frequency.setValueAtTime(440, t);
          osc.frequency.setValueAtTime(554.37, t + 0.08);
          osc.frequency.setValueAtTime(659.25, t + 0.16);
          gain.gain.setValueAtTime(0.1, t);
          gain.gain.exponentialRampToValueAtTime(0.001, t + 0.35);
          osc.start(t);
          osc.stop(t + 0.36);
        }
      } catch (e) {}
    }
  </script>

  <!-- WebGL Cyber Shader & Dynamic Theme Uniforms -->
  <script>
    var THEMES = {
      teal: {
        css: {
          desktop: '#008080', chassis: '#c0c0c0', surface: '#ffffff', text: '#000000', muted: '#555555',
          accent: '#000080', titlebar: 'linear-gradient(90deg, #000080 0%, #1084d0 100%)', titlebarText: '#ffffff',
          bL: '#ffffff', bD: '#000000', bH: '#dfdfdf', bS: '#808080'
        },
        shader: {
          sky: [0.005, 0.04, 0.08],
          grid: [0.0, 0.50, 0.50],
          glow: [0.15, 0.85, 0.95],
          sun: [0.9, 0.2, 0.6]
        }
      },
      matrix: {
        css: {
          desktop: '#040b04', chassis: '#0d1f0d', surface: '#051005', text: '#22ff55', muted: '#169933',
          accent: '#00cc33', titlebar: 'linear-gradient(90deg, #003b00 0%, #008f11 100%)', titlebarText: '#00ff41',
          bL: '#00ff41', bD: '#001a00', bH: '#008f11', bS: '#002200'
        },
        shader: {
          sky: [0.005, 0.02, 0.005],
          grid: [0.0, 0.85, 0.20],
          glow: [0.2, 1.0, 0.4],
          sun: [0.0, 1.0, 0.3]
        }
      },
      cyberpunk: {
        css: {
          desktop: '#0d0221', chassis: '#1a103c', surface: '#0f0926', text: '#f0e6ff', muted: '#9d8ec2',
          accent: '#00f0ff', titlebar: 'linear-gradient(90deg, #ff007f 0%, #7928ca 100%)', titlebarText: '#ffffff',
          bL: '#ff007f', bD: '#000000', bH: '#3c236e', bS: '#090317'
        },
        shader: {
          sky: [0.04, 0.01, 0.08],
          grid: [1.0, 0.0, 0.55],
          glow: [0.0, 0.9, 1.0],
          sun: [1.0, 0.8, 0.0]
        }
      },
      desert: {
        css: {
          desktop: '#7a5230', chassis: '#d7c4b0', surface: '#fcf8f2', text: '#2c1d11', muted: '#7a624f',
          accent: '#8a4b22', titlebar: 'linear-gradient(90deg, #8a4b22 0%, #c47c3b 100%)', titlebarText: '#ffffff',
          bL: '#ffffff', bD: '#3b291a', bH: '#ece2d6', bS: '#9e856e'
        },
        shader: {
          sky: [0.08, 0.04, 0.02],
          grid: [0.85, 0.45, 0.15],
          glow: [1.0, 0.7, 0.3],
          sun: [1.0, 0.35, 0.1]
        }
      },
      nt_blue: {
        css: {
          desktop: '#1e3f66', chassis: '#b8c7d9', surface: '#ffffff', text: '#0b1a2b', muted: '#486581',
          accent: '#0e2a47', titlebar: 'linear-gradient(90deg, #0e2a47 0%, #2b6cb0 100%)', titlebarText: '#ffffff',
          bL: '#ffffff', bD: '#102a43', bH: '#d5e0ec', bS: '#768fa8'
        },
        shader: {
          sky: [0.01, 0.03, 0.09],
          grid: [0.15, 0.45, 0.85],
          glow: [0.4, 0.75, 1.0],
          sun: [0.2, 0.6, 1.0]
        }
      },
      burgundy: {
        css: {
          desktop: '#421424', chassis: '#d1b8c2', surface: '#fffbfa', text: '#290613', muted: '#754656',
          accent: '#5e0d29', titlebar: 'linear-gradient(90deg, #590925 0%, #9e1f44 100%)', titlebarText: '#ffffff',
          bL: '#ffffff', bD: '#300516', bH: '#e4cfd7', bS: '#8f6a78'
        },
        shader: {
          sky: [0.06, 0.01, 0.03],
          grid: [0.75, 0.12, 0.30],
          glow: [0.95, 0.35, 0.55],
          sun: [1.0, 0.4, 0.3]
        }
      },
      slate: {
        css: {
          desktop: '#141416', chassis: '#26282e', surface: '#191a1e', text: '#e2e4e9', muted: '#8b8e97',
          accent: '#60a5fa', titlebar: 'linear-gradient(90deg, #2d3038 0%, #525866 100%)', titlebarText: '#ffffff',
          bL: '#4d525f', bD: '#000000', bH: '#383b44', bS: '#101114'
        },
        shader: {
          sky: [0.02, 0.02, 0.03],
          grid: [0.35, 0.45, 0.60],
          glow: [0.55, 0.70, 0.95],
          sun: [0.7, 0.8, 1.0]
        }
      }
    };

    var currentShaderTheme = THEMES.teal.shader;

    function applyTheme(themeKey) {
      var t = THEMES[themeKey] || THEMES.teal;
      localStorage.setItem('win95_theme', themeKey);
      currentShaderTheme = t.shader;

      var r = document.documentElement.style;
      r.setProperty('--win-desktop-bg', t.css.desktop);
      r.setProperty('--win-chassis-bg', t.css.chassis);
      r.setProperty('--win-surface-bg', t.css.surface);
      r.setProperty('--win-text-color', t.css.text);
      r.setProperty('--win-text-muted', t.css.muted);
      r.setProperty('--win-accent-color', t.css.accent);
      r.setProperty('--win-titlebar-bg', t.css.titlebar);
      r.setProperty('--win-titlebar-text', t.css.titlebarText);
      r.setProperty('--win-bevel-light', t.css.bL);
      r.setProperty('--win-bevel-dark', t.css.bD);
      r.setProperty('--win-bevel-highlight', t.css.bH);
      r.setProperty('--win-bevel-shadow', t.css.bS);

      playRetroSound('click');
      closeThemeModal();
    }

    function openThemeModal() {
      var m = document.getElementById('themeModal');
      if (m) m.classList.remove('hidden');
      playRetroSound('click');
    }
    function closeThemeModal() {
      var m = document.getElementById('themeModal');
      if (m) m.classList.add('hidden');
    }

    (function() {
      var saved = localStorage.getItem('win95_theme') || 'teal';
      if (THEMES[saved]) {
        applyTheme(saved);
      }
    })();

    (function() {
      var canvas = document.getElementById('shader-canvas-cyber');
      if (!canvas) return;

      function syncSize() {
        var w = window.innerWidth || 1280;
        var h = window.innerHeight || 720;
        if (canvas.width !== w || canvas.height !== h) {
          canvas.width = w;
          canvas.height = h;
        }
      }
      window.addEventListener('resize', syncSize);
      syncSize();

      var gl = canvas.getContext('webgl') || canvas.getContext('experimental-webgl');
      if (!gl) return;

      gl.getExtension('OES_standard_derivatives');

      var vs = [
        'attribute vec2 a_position;',
        'varying vec2 v_texCoord;',
        'void main() {',
        '  v_texCoord = a_position * 0.5 + 0.5;',
        '  gl_Position = vec4(a_position, 0.0, 1.0);',
        '}'
      ].join('\n');

      var fs = [
        '#extension GL_OES_standard_derivatives : enable',
        'precision highp float;',
        'uniform float u_time;',
        'uniform vec2 u_resolution;',
        'uniform vec2 u_mouse;',
        'uniform vec3 u_color_sky;',
        'uniform vec3 u_color_grid;',
        'uniform vec3 u_color_glow;',
        'uniform vec3 u_color_sun;',
        'varying vec2 v_texCoord;',
        'void main() {',
        '  vec2 uv = gl_FragCoord.xy / u_resolution.xy;',
        '  vec2 p = (gl_FragCoord.xy - 0.5 * u_resolution.xy) / min(u_resolution.x, u_resolution.y);',
        '  vec2 mouseNorm = (u_mouse - 0.5 * u_resolution.xy) / min(u_resolution.x, u_resolution.y);',
        '  p.x += mouseNorm.x * 0.04;',
        '  float horizon = -0.05;',
        '  vec3 col = u_color_sky;',
        '  if (p.y < horizon) {',
        '    float depth = horizon - p.y;',
        '    float z = 0.5 / depth;',
        '    float x = p.x * z;',
        '    float speed = u_time * 1.1;',
        '    vec2 gridUv = vec2(x * 1.8, z - speed);',
        '    #if defined(GL_OES_standard_derivatives)',
        '      vec2 grid = abs(fract(gridUv - 0.5) - 0.5) / max(fwidth(gridUv), 0.001);',
        '      float line = min(grid.x, grid.y);',
        '      float gridIntensity = 1.0 - clamp(line, 0.0, 1.0);',
        '    #else',
        '      vec2 grid = abs(fract(gridUv - 0.5) - 0.5);',
        '      float line = min(grid.x, grid.y);',
        '      float gridIntensity = smoothstep(0.08, 0.0, line);',
        '    #endif',
        '    float fog = smoothstep(0.0, 0.65, depth);',
        '    float horizonFade = smoothstep(0.01, 0.12, depth);',
        '    vec3 floorColor = mix(u_color_grid, u_color_glow, clamp(gridIntensity * 1.5, 0.0, 1.0));',
        '    col = mix(col, floorColor, gridIntensity * fog * horizonFade * 0.95);',
        '    col += u_color_grid * 0.22 * fog * horizonFade;',
        '  } else {',
        '    float skyY = p.y - horizon;',
        '    float horizonGlow = exp(-skyY * 20.0);',
        '    col += u_color_glow * horizonGlow * 1.25;',
        '    float haze = exp(-skyY * 4.0);',
        '    col += u_color_grid * haze * 0.6;',
        '    vec2 sunPos = vec2(0.0, horizon + 0.18);',
        '    float sunDist = length(p - sunPos);',
        '    float sunRadius = 0.28;',
        '    if (p.y > horizon && sunDist < sunRadius) {',
        '      float slats = sin(p.y * 120.0 - u_time * 2.0);',
        '      float slatMask = step(0.0, slats);',
        '      float sunGrad = (p.y - horizon) / (sunRadius * 2.0);',
        '      vec3 sunColor = mix(u_color_glow, u_color_sun, sunGrad);',
        '      float sunGlow = smoothstep(sunRadius, sunRadius - 0.04, sunDist);',
        '      col += sunColor * sunGlow * (0.65 + 0.35 * slatMask);',
        '    }',
        '    vec2 starUv = p * 60.0;',
        '    vec2 starId = floor(starUv);',
        '    float starRand = fract(sin(dot(starId, vec2(12.9898, 78.233))) * 43758.5453);',
        '    if (starRand > 0.97) {',
        '      float dist = length(fract(starUv) - 0.5);',
        '      float twinkle = 0.5 + 0.5 * sin(u_time * 3.5 + starRand * 25.0);',
        '      col += vec3(0.85, 0.95, 1.0) * smoothstep(0.18, 0.0, dist) * twinkle * 0.8;',
        '    }',
        '  }',
        '  float scanline = sin(uv.y * u_resolution.y * 1.8) * 0.07;',
        '  col -= scanline;',
        '  vec2 vigUv = uv * (1.0 - uv.yx);',
        '  float vig = vigUv.x * vigUv.y * 16.0;',
        '  vig = clamp(pow(vig, 0.22), 0.0, 1.0);',
        '  col *= vig;',
        '  gl_FragColor = vec4(col, 1.0);',
        '}'
      ].join('\n');

      function compile(type, src) {
        var s = gl.createShader(type);
        gl.shaderSource(s, src);
        gl.compileShader(s);
        return s;
      }

      var prog = gl.createProgram();
      gl.attachShader(prog, compile(gl.VERTEX_SHADER, vs));
      gl.attachShader(prog, compile(gl.FRAGMENT_SHADER, fs));
      gl.linkProgram(prog);
      gl.useProgram(prog);

      var buf = gl.createBuffer();
      gl.bindBuffer(gl.ARRAY_BUFFER, buf);
      gl.bufferData(gl.ARRAY_BUFFER, new Float32Array([-1,-1, 1,-1, -1,1, 1,1]), gl.STATIC_DRAW);

      var pos = gl.getAttribLocation(prog, 'a_position');
      gl.enableVertexAttribArray(pos);
      gl.vertexAttribPointer(pos, 2, gl.FLOAT, false, 0, 0);

      var uTime = gl.getUniformLocation(prog, 'u_time');
      var uRes = gl.getUniformLocation(prog, 'u_resolution');
      var uMouse = gl.getUniformLocation(prog, 'u_mouse');
      var uColSky = gl.getUniformLocation(prog, 'u_color_sky');
      var uColGrid = gl.getUniformLocation(prog, 'u_color_grid');
      var uColGlow = gl.getUniformLocation(prog, 'u_color_glow');
      var uColSun = gl.getUniformLocation(prog, 'u_color_sun');

      var mouse = { x: canvas.width / 2, y: canvas.height / 2 };
      window.addEventListener('mousemove', function(e) {
        mouse.x = e.clientX;
        mouse.y = canvas.height - e.clientY;
      });

      function render(t) {
        syncSize();
        gl.viewport(0, 0, canvas.width, canvas.height);
        if (uTime) gl.uniform1f(uTime, t * 0.001);
        if (uRes) gl.uniform2f(uRes, canvas.width, canvas.height);
        if (uMouse) gl.uniform2f(uMouse, mouse.x, mouse.y);
        
        if (uColSky) gl.uniform3fv(uColSky, currentShaderTheme.sky);
        if (uColGrid) gl.uniform3fv(uColGrid, currentShaderTheme.grid);
        if (uColGlow) gl.uniform3fv(uColGlow, currentShaderTheme.glow);
        if (uColSun) gl.uniform3fv(uColSun, currentShaderTheme.sun);

        gl.drawArrays(gl.TRIANGLE_STRIP, 0, 4);
        requestAnimationFrame(render);
      }
      render(0);
    })();

    function fillProfile(email, password, roleName) {
      var emailInput = document.getElementById('input-email');
      var passInput = document.getElementById('input-password');
      var statusText = document.getElementById('status-text');
      var statusIndicator = document.getElementById('status-indicator');

      if (emailInput && passInput) {
        emailInput.value = email;
        passInput.value = password;

        if (statusText) {
          var rawStatus = 'STATUS: LOADED_' + roleName;
          statusText.textContent = (window.Win95I18n && Win95I18n.getLang() === 'en') ? Win95I18n.t(rawStatus) : rawStatus;
          statusText.style.color = 'var(--win-accent-color, #000080)';
        }
        if (statusIndicator) {
          statusIndicator.className = 'w-2 h-2 rounded-none bg-blue-600 inline-block shrink-0 animate-ping';
          setTimeout(function() {
            statusIndicator.className = 'w-2 h-2 rounded-none bg-blue-600 inline-block shrink-0';
          }, 400);
        }
        playRetroSound('chord');
        passInput.focus();
      }
    }

    function toggleStartMenu() {
      var menu = document.getElementById('start-menu-popup');
      var btn = document.getElementById('start-button');
      if (menu) {
        var isHidden = menu.classList.contains('hidden');
        if (isHidden) {
          menu.classList.remove('hidden');
          if (btn) btn.classList.add('win-btn-pressed');
          playRetroSound('click');
        } else {
          menu.classList.add('hidden');
          if (btn) btn.classList.remove('win-btn-pressed');
        }
      }
    }

    document.addEventListener('click', function(e) {
      var startMenu = document.getElementById('start-menu-popup');
      var startBtn = document.getElementById('start-button');
      if (startMenu && !startMenu.contains(e.target) && (!startBtn || !startBtn.contains(e.target))) {
        startMenu.classList.add('hidden');
        if (startBtn) startBtn.classList.remove('win-btn-pressed');
      }
    });

    function updateClock() {
      var now = new Date();
      var h = String(now.getHours()).padStart(2, '0');
      var m = String(now.getMinutes()).padStart(2, '0');
      var el = document.getElementById('system-clock');
      if (el) el.innerText = h + ':' + m;
    }
    updateClock();
    setInterval(updateClock, 1000);
  </script>
</body>
</html>`

const registerTmpl = `<!DOCTYPE html>
<html lang="ru">
<head>
  <meta charset="UTF-8"><meta name="viewport" content="width=device-width, initial-scale=1">
  <title>SETUP.EXE — Мастер регистрации BulBaHunt 95</title>
  <script src="/static/js/i18n.js"></script>
  <link rel="preconnect" href="https://fonts.googleapis.com">
  <link rel="preconnect" href="https://fonts.gstatic.com" crossorigin>
  <link href="https://fonts.googleapis.com/css2?family=Arimo:wght@400;700&family=Courier+Prime:wght@400;700&family=Material+Symbols+Outlined:opsz,wght,FILL,GRAD@20..48,100..700,0..1,-50..200&display=swap" rel="stylesheet"/>
  <style>
    * { box-sizing: border-box; }
    :root {
      --win-desktop-bg: #008080;
      --win-chassis-bg: #c0c0c0;
      --win-surface-bg: #ffffff;
      --win-text-color: #000000;
      --win-text-muted: #555555;
      --win-accent-color: #000080;
      --win-titlebar-bg: linear-gradient(90deg, #000080 0%, #1084d0 100%);
      --win-titlebar-text: #ffffff;
      --win-bevel-light: #ffffff;
      --win-bevel-highlight: #dfdfdf;
      --win-bevel-shadow: #808080;
      --win-bevel-dark: #000000;
      --win-sunken-bg: #dfdfdf;
    }
    body {
      background-color: var(--win-desktop-bg, #008080);
      margin: 0; padding: 0;
      font-family: 'Arimo', Tahoma, sans-serif;
      font-size: 12px; color: var(--win-text-color, #000);
      min-height: 100vh;
      display: flex; flex-direction: column;
      justify-content: center; align-items: center;
      padding-bottom: 40px;
      transition: background-color 0.2s ease;
    }
    .win-dialog {
      background-color: var(--win-chassis-bg, #c0c0c0);
      box-shadow: inset 1px 1px 0px var(--win-bevel-light, #ffffff),
                  inset -1px -1px 0px var(--win-bevel-dark, #000000),
                  inset 2px 2px 0px var(--win-bevel-highlight, #dfdfdf),
                  inset -2px -2px 0px var(--win-bevel-shadow, #808080);
      padding: 3px;
      width: 500px;
      max-width: 95vw;
      color: var(--win-text-color, #000);
    }
    .win-titlebar {
      background: var(--win-titlebar-bg, linear-gradient(90deg, #000080 0%, #1084d0 100%));
      color: var(--win-titlebar-text, #ffffff);
      padding: 3px 6px;
      font-weight: bold; font-size: 12px;
      display: flex; align-items: center; justify-content: space-between;
      letter-spacing: 0.3px;
    }
    .win-title-btn {
      width: 16px; height: 14px;
      background-color: var(--win-chassis-bg, #c0c0c0);
      box-shadow: inset 1px 1px 0px var(--win-bevel-light, #ffffff),
                  inset -1px -1px 0px var(--win-bevel-dark, #000000),
                  inset 2px 2px 0px var(--win-bevel-highlight, #dfdfdf),
                  inset -2px -2px 0px var(--win-bevel-shadow, #808080);
      border: none; font-size: 10px; font-weight: bold;
      display: flex; align-items: center; justify-content: center;
      cursor: pointer; line-height: 1; color: var(--win-text-color, #000000);
    }
    .win-body { padding: 14px; }
    .win-field {
      box-shadow: inset 1px 1px 0px var(--win-bevel-dark, #000000),
                  inset -1px -1px 0px var(--win-bevel-light, #ffffff),
                  inset 2px 2px 0px var(--win-bevel-shadow, #808080),
                  inset -2px -2px 0px var(--win-bevel-highlight, #dfdfdf);
      background-color: var(--win-surface-bg, #ffffff);
      color: var(--win-text-color, #000);
      border: none; padding: 5px 8px;
      font-family: inherit; font-size: 13px;
      width: 100%; outline: none;
    }
    .win-field:focus { outline: 1px dotted var(--win-accent-color, #000080); }
    .win-btn {
      background-color: var(--win-chassis-bg, #c0c0c0);
      box-shadow: inset 1px 1px 0px var(--win-bevel-light, #ffffff),
                  inset -1px -1px 0px var(--win-bevel-dark, #000000),
                  inset 2px 2px 0px var(--win-bevel-highlight, #dfdfdf),
                  inset -2px -2px 0px var(--win-bevel-shadow, #808080);
      border: 1px solid var(--win-bevel-dark, #000000);
      padding: 5px 14px;
      font-family: inherit; font-size: 12px; font-weight: bold;
      cursor: pointer; display: inline-flex; align-items: center; justify-content: center; gap: 4px;
      text-decoration: none; color: var(--win-text-color, #000000);
    }
    .win-btn:active {
      box-shadow: inset 1px 1px 0px var(--win-bevel-dark, #000000), inset -1px -1px 0px var(--win-bevel-light, #ffffff);
      transform: translate(1px, 1px);
    }
    .win-btn-active {
      box-shadow: inset 1px 1px 0px var(--win-bevel-dark, #000000), inset -1px -1px 0px var(--win-bevel-light, #ffffff);
      background-color: var(--win-sunken-bg, #dfdfdf);
      font-weight: bold;
    }
    .win-group {
      border: 1px solid var(--win-bevel-shadow, #808080);
      box-shadow: inset 1px 1px 0px var(--win-bevel-light, #ffffff);
      padding: 8px 10px;
      margin-top: 10px;
    }
    .win-taskbar {
      position: fixed; bottom: 0; left: 0; right: 0; height: 36px;
      background-color: var(--win-chassis-bg, #c0c0c0);
      box-shadow: inset 1px 1px 0px var(--win-bevel-light, #ffffff),
                  inset -1px -1px 0px var(--win-bevel-dark, #000000),
                  inset 2px 2px 0px var(--win-bevel-highlight, #dfdfdf),
                  inset -2px -2px 0px var(--win-bevel-shadow, #808080);
      display: flex; align-items: center; justify-content: space-between;
      padding: 2px 6px; z-index: 100;
      color: var(--win-text-color, #000);
    }
    [style*="color:#000080"], [style*="color: #000080"] { color: var(--win-accent-color) !important; }
    [style*="color:#555"], [style*="color: #555"] { color: var(--win-text-muted) !important; }
  </style>
</head>
<body>
  <div class="win-dialog">
    <div class="win-titlebar">
      <div style="display:flex;align-items:center;gap:6px;">
        <span class="material-symbols-outlined" style="font-size:16px;">how_to_reg</span>
        <span>SETUP.EXE — Мастер создания новой учетной записи</span>
      </div>
      <div style="display:flex;gap:2px;">
        <button class="win-title-btn" onclick="window.location.href='/login'">_</button>
        <button class="win-title-btn" onclick="window.location.href='/login'">✕</button>
      </div>
    </div>

    <div class="win-body">
      <div style="display:flex;align-items:center;gap:12px;margin-bottom:12px;padding-bottom:10px;border-bottom:1px solid #808080;box-shadow:0 1px 0 #ffffff;">
        <div style="width:40px;height:40px;background:#008080;display:flex;align-items:center;justify-content:center;color:#fff;box-shadow:inset 1px 1px 0 #fff,inset -1px -1px 0 #000;">
          <span class="material-symbols-outlined" style="font-size:28px;">person_add</span>
        </div>
        <div>
          <div style="font-weight:bold;font-size:14px;color:#000080;">Мастер регистрации профиля</div>
          <div style="color:#555;">Шаг 1 из 1: выберите тип учетной записи и заполните реквизиты</div>
        </div>
      </div>

      <!-- Переключатель роли (Аутентичные табы Win95) -->
      <div style="display:flex;gap:4px;margin-bottom:10px;">
        <button type="button" id="btnCandidate" class="win-btn {{if ne .AccountType "employer"}}win-btn-active{{end}}" style="flex:1;" onclick="setRole('candidate')">
          👤 Профиль соискателя (IT)
        </button>
        <button type="button" id="btnEmployer" class="win-btn {{if eq .AccountType "employer"}}win-btn-active{{end}}" style="flex:1;" onclick="setRole('employer')">
          🏢 Профиль компании (Работодатель)
        </button>
      </div>

      {{if .Error}}
      <div style="background:#ffdad6;border:1px solid #ba1a1a;padding:6px 10px;margin-bottom:12px;display:flex;align-items:center;gap:8px;color:#93000a;font-weight:bold;">
        <span class="material-symbols-outlined" style="font-size:18px;">error</span>
        <span>{{.Error}}</span>
      </div>
      {{end}}

      <form method="POST" action="/register" id="regForm">
        <input type="hidden" name="account_type" id="accountTypeInput" value="{{if eq .AccountType "employer"}}employer{{else}}candidate{{end}}">

        <!-- Поля для соискателя -->
        <div id="candidateFields" style="{{if eq .AccountType "employer"}}display:none;{{end}}">
          <div style="display:grid;grid-template-columns:1fr 1fr;gap:8px;margin-bottom:8px;">
            <div>
              <label style="display:block;margin-bottom:2px;font-weight:bold;">Имя *</label>
              <input type="text" name="first_name" id="inpFirstName" class="win-field" value="{{.Name}}">
            </div>
            <div>
              <label style="display:block;margin-bottom:2px;font-weight:bold;">Фамилия *</label>
              <input type="text" name="last_name" id="inpLastName" class="win-field">
            </div>
          </div>
        </div>

        <!-- Поля для работодателя -->
        <div id="employerFields" style="{{if ne .AccountType "employer"}}display:none;{{end}}">
          <div style="margin-bottom:8px;">
            <label style="display:block;margin-bottom:2px;font-weight:bold;">Название компании / юрлица *</label>
            <input type="text" name="company_name" id="inpCompanyName" class="win-field" placeholder="ООО 'ТехноИнновации'" value="{{.Name}}">
          </div>
          <div style="display:grid;grid-template-columns:1fr 1fr;gap:8px;margin-bottom:8px;">
            <div>
              <label style="display:block;margin-bottom:2px;font-weight:bold;">Контактное лицо:</label>
              <input type="text" name="contact_person" class="win-field" placeholder="Анна Смирнова">
            </div>
            <div>
              <label style="display:block;margin-bottom:2px;font-weight:bold;">Телефон:</label>
              <input type="text" name="phone" class="win-field" placeholder="+7 999 000-00-00">
            </div>
          </div>
          <div style="margin-bottom:8px;">
            <label style="display:block;margin-bottom:2px;font-weight:bold;">ИНН организации (необязательно):</label>
            <input type="text" name="inn" class="win-field" placeholder="7700000000">
          </div>
        </div>

        <div style="margin-bottom:8px;">
          <label style="display:block;margin-bottom:2px;font-weight:bold;">Email адрес *</label>
          <input type="email" name="email" class="win-field" value="{{.Email}}" placeholder="name@domain.ru" required>
        </div>

        <div style="margin-bottom:14px;">
          <label style="display:block;margin-bottom:2px;font-weight:bold;">Пароль (минимум 6 символов) *</label>
          <input type="password" name="password" class="win-field" minlength="6" placeholder="••••••••" required>
        </div>

        <div style="display:flex;justify-content:space-between;align-items:center;margin-top:12px;border-top:1px solid #808080;padding-top:12px;">
          <a href="/login" class="win-btn">← Отмена [Вход]</a>
          <button type="submit" id="submitBtn" class="win-btn" style="background:#dfdfdf;padding:5px 16px;">
            [ Далее &gt; ] Зарегистрироваться
          </button>
        </div>
      </form>
    </div>

    <div style="box-shadow:inset 1px 1px 0 #808080,inset -1px -1px 0 #fff;background:#dfdfdf;padding:2px 6px;display:flex;justify-content:space-between;font-family:'Courier Prime',monospace;font-size:10px;">
      <span>INSTALL_WIZARD_V4.2</span>
      <span>READY</span>
    </div>
  </div>

  <footer class="win-taskbar">
    <div style="display:flex;align-items:center;gap:4px;">
      <a href="/login" class="win-btn" style="height:28px;padding:2px 8px;font-weight:bold;text-decoration:none;">
        <span style="display:inline-block;width:14px;height:14px;background:#000080;color:#fff;text-align:center;line-height:14px;font-size:10px;margin-right:4px;">❖</span>
        <span>Вход</span>
      </a>
      <div style="height:24px;width:2px;border-left:1px solid #808080;border-right:1px solid #ffffff;margin:0 4px;"></div>
      <div style="box-shadow:inset 1px 1px 0 #000,inset -1px -1px 0 #fff;background:#dfdfdf;padding:4px 8px;font-weight:bold;font-size:11px;display:flex;align-items:center;gap:4px;">
        <span class="material-symbols-outlined" style="font-size:14px;color:#000080;">tune</span>
        <span>SETUP.EXE</span>
      </div>
    </div>
    <div style="box-shadow:inset 1px 1px 0 #808080,inset -1px -1px 0 #ffffff;background:#c0c0c0;padding:3px 10px;font-family:'Courier Prime',monospace;font-size:11px;display:flex;align-items:center;gap:6px;">
      <button type="button" class="win-btn win95-lang-toggle" onclick="Win95I18n.toggle()" style="padding:1px 6px;font-size:10px;font-weight:bold;" title="Сменить язык (RU / EN)">🌐 RU</button>
      <span class="material-symbols-outlined" style="font-size:14px;">volume_up</span>
      <span id="win-clock">12:00</span>
    </div>
  </footer>

  <script>
    (function() {
      const themes = {
        teal: { desktop: '#008080', chassis: '#c0c0c0', surface: '#ffffff', text: '#000000', muted: '#555555', accent: '#000080', titlebar: 'linear-gradient(90deg, #000080 0%, #1084d0 100%)', titlebarText: '#ffffff', bL: '#ffffff', bD: '#000000', bH: '#dfdfdf', bS: '#808080' },
        matrix: { desktop: '#050d07', chassis: '#0d1f12', surface: '#040a05', text: '#00ff41', muted: '#009926', accent: '#00ff66', titlebar: 'linear-gradient(90deg, #003800 0%, #008f11 100%)', titlebarText: '#00ff41', bL: '#00ff41', bD: '#000000', bH: '#1f4d27', bS: '#06170a' },
        cyberpunk: { desktop: '#0d0221', chassis: '#1a103c', surface: '#0f0926', text: '#f0e6ff', muted: '#9d8ec2', accent: '#00f0ff', titlebar: 'linear-gradient(90deg, #ff007f 0%, #7928ca 100%)', titlebarText: '#ffffff', bL: '#ff007f', bD: '#000000', bH: '#3c236e', bS: '#090317' },
        desert: { desktop: '#7a5230', chassis: '#d7c4b0', surface: '#fcf8f2', text: '#2c1d11', muted: '#7a624f', accent: '#8a4b22', titlebar: 'linear-gradient(90deg, #8a4b22 0%, #c47c3b 100%)', titlebarText: '#ffffff', bL: '#ffffff', bD: '#3b291a', bH: '#ece2d6', bS: '#9e856e' },
        nt_blue: { desktop: '#1e3f66', chassis: '#b8c7d9', surface: '#ffffff', text: '#0b1a2b', muted: '#486581', accent: '#0e2a47', titlebar: 'linear-gradient(90deg, #0e2a47 0%, #2b6cb0 100%)', titlebarText: '#ffffff', bL: '#ffffff', bD: '#102a43', bH: '#d5e0ec', bS: '#768fa8' },
        burgundy: { desktop: '#421424', chassis: '#d1b8c2', surface: '#fffbfa', text: '#290613', muted: '#754656', accent: '#5e0d29', titlebar: 'linear-gradient(90deg, #590925 0%, #9e1f44 100%)', titlebarText: '#ffffff', bL: '#ffffff', bD: '#300516', bH: '#e4cfd7', bS: '#8f6a78' },
        slate: { desktop: '#141416', chassis: '#26282e', surface: '#191a1e', text: '#e2e4e9', muted: '#8b8e97', accent: '#60a5fa', titlebar: 'linear-gradient(90deg, #2d3038 0%, #525866 100%)', titlebarText: '#ffffff', bL: '#4d525f', bD: '#000000', bH: '#383b44', bS: '#101114' }
      };
      const t = themes[localStorage.getItem('win95_theme') || 'teal'] || themes.teal;
      const r = document.documentElement.style;
      r.setProperty('--win-desktop-bg', t.desktop);
      r.setProperty('--win-chassis-bg', t.chassis);
      r.setProperty('--win-surface-bg', t.surface);
      r.setProperty('--win-text-color', t.text);
      r.setProperty('--win-text-muted', t.muted);
      r.setProperty('--win-accent-color', t.accent);
      r.setProperty('--win-titlebar-bg', t.titlebar);
      r.setProperty('--win-titlebar-text', t.titlebarText);
      r.setProperty('--win-bevel-light', t.bL);
      r.setProperty('--win-bevel-dark', t.bD);
      r.setProperty('--win-bevel-highlight', t.bH);
      r.setProperty('--win-bevel-shadow', t.bS);
    })();
    function setRole(role) {
      document.getElementById('accountTypeInput').value = role;
      const isEmp = role === 'employer';
      document.getElementById('btnCandidate').className = 'win-btn ' + (!isEmp ? 'win-btn-active' : '');
      document.getElementById('btnEmployer').className = 'win-btn ' + (isEmp ? 'win-btn-active' : '');
      document.getElementById('candidateFields').style.display = isEmp ? 'none' : 'block';
      document.getElementById('employerFields').style.display = isEmp ? 'block' : 'none';
      
      if (isEmp) {
        document.getElementById('inpFirstName').removeAttribute('required');
        document.getElementById('inpLastName').removeAttribute('required');
        document.getElementById('inpCompanyName').setAttribute('required', 'required');
        const txt = '[ Далее > ] Зарегистрировать компанию';
        document.getElementById('submitBtn').textContent = (window.Win95I18n && Win95I18n.getLang() === 'en') ? Win95I18n.t(txt) : txt;
      } else {
        document.getElementById('inpCompanyName').removeAttribute('required');
        document.getElementById('inpFirstName').setAttribute('required', 'required');
        document.getElementById('inpLastName').setAttribute('required', 'required');
        const txt = '[ Далее > ] Зарегистрироваться как соискатель';
        document.getElementById('submitBtn').textContent = (window.Win95I18n && Win95I18n.getLang() === 'en') ? Win95I18n.t(txt) : txt;
      }
    }
    window.addEventListener('DOMContentLoaded', () => {
      setRole(document.getElementById('accountTypeInput').value);
    });
    window.addEventListener('win95:langchange', () => {
      setRole(document.getElementById('accountTypeInput').value);
    });
    function updateClock() {
      const now = new Date();
      const h = String(now.getHours()).padStart(2, '0');
      const m = String(now.getMinutes()).padStart(2, '0');
      const el = document.getElementById('win-clock');
      if (el) el.innerText = h + ':' + m;
    }
    updateClock();
    setInterval(updateClock, 1000);
  </script>
</body>
</html>`
