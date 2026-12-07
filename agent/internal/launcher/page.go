package launcher

import (
	"encoding/json"
	"net/http"
	"strings"
)

// Handler sert la petite fenêtre de choix (GET /launcher).
// Le jeton est injecté dans la page pour qu'elle puisse appeler POST /api/launch.
func Handler(token string) http.Handler {
	cfg, _ := json.Marshal(map[string]any{"token": token, "canApp": CanOpenApp()})
	page := strings.Replace(pageHTML, "/*CONFIG*/", "window.__DASH__="+string(cfg)+";", 1)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Header().Set("Cache-Control", "no-store")
		_, _ = w.Write([]byte(page))
	})
}

// pageHTML : même DA que le dashboard et le portfolio (noir, vert, typo terminal).
const pageHTML = `<!doctype html>
<html lang="fr">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>Dash-safety</title>
<link rel="icon" href="/favicon.svg">
<script>/*CONFIG*/document.documentElement.dataset.theme=(()=>{try{return localStorage.getItem('theme')}catch{}})()||(matchMedia('(prefers-color-scheme: light)').matches?'light':'dark')</script>
<style>
:root{color-scheme:dark;--bg:#0b0b0a;--fg:#ecebe4;--dim:#8f8f88;--rule:#262624;--green:#c8f56c;--sans:Inter,ui-sans-serif,system-ui,-apple-system,"Segoe UI",Roboto,sans-serif;--mono:ui-monospace,"JetBrains Mono",Consolas,monospace}
:root[data-theme=light]{color-scheme:light;--bg:#f4f3ee;--fg:#151514;--dim:#64645e;--rule:#dad9d1;--green:#3d6b00}
*{box-sizing:border-box}
body{margin:0;min-height:100vh;display:grid;place-items:center;background:var(--bg);color:var(--fg);font:15px/1.5 var(--sans);-webkit-font-smoothing:antialiased}
main{width:min(100% - 40px,400px)}
.brand{display:flex;align-items:center;gap:10px;margin-bottom:22px;font-weight:600}
.mark{display:grid;place-items:center;width:28px;height:28px;border:1px solid var(--rule);border-radius:50%;font:600 10px var(--mono);color:var(--green)}
.label{display:flex;align-items:center;gap:10px;margin:0 0 12px;color:var(--dim);font:12px var(--mono)}
.label::before{content:"[01]";color:var(--green)}
.label::after{content:"";flex:1;border-top:1px solid var(--rule)}
.choices{display:grid;border-top:1px solid var(--rule);border-left:1px solid var(--rule)}
button.choice{display:grid;gap:2px;padding:16px 18px;border:0;border-right:1px solid var(--rule);border-bottom:1px solid var(--rule);background:color-mix(in srgb,var(--fg) 2%,transparent);color:var(--fg);text-align:left;font:inherit;cursor:pointer;transition:background .15s}
button.choice:hover,button.choice:focus-visible{background:color-mix(in srgb,var(--fg) 5%,transparent);outline:none}
button.choice:hover b,button.choice:focus-visible b{color:var(--green)}
button.choice b{font-size:16px;letter-spacing:-.02em}
button.choice b::before{content:"> ";color:var(--green);font:13px var(--mono)}
button.choice span{color:var(--dim);font-size:13px}
button.choice[disabled]{opacity:.45;cursor:not-allowed}
.status{min-height:1.5em;margin:14px 0 0;color:var(--dim);font:12px var(--mono)}
</style>
</head>
<body>
<main>
  <div class="brand"><span class="mark" aria-hidden="true">DS</span>Dash-safety</div>
  <p class="label">Comment veux-tu l'ouvrir ?</p>
  <div class="choices">
    <button class="choice" type="button" data-mode="app" autofocus>
      <b>Application</b>
      <span>Dans sa propre fenêtre, comme un logiciel installé.</span>
    </button>
    <button class="choice" type="button" data-mode="web">
      <b>Navigateur</b>
      <span>Dans un onglet de ton navigateur habituel.</span>
    </button>
  </div>
  <p class="status" role="status"></p>
</main>
<script>
const cfg = window.__DASH__ || {};
const status = document.querySelector('.status');
const appButton = document.querySelector('[data-mode=app]');
if (!cfg.canApp) {
  appButton.disabled = true;
  appButton.querySelector('span').textContent = 'Indisponible : ni Edge ni Chrome trouvé sur ce PC.';
}
document.querySelectorAll('[data-mode]').forEach((button) => button.addEventListener('click', async () => {
  status.textContent = 'ouverture…';
  try {
    const res = await fetch('/api/launch?mode=' + button.dataset.mode, { method: 'POST', headers: { Authorization: 'Bearer ' + cfg.token } });
    if (!res.ok) throw new Error(res.status);
    status.textContent = 'c’est ouvert, tu peux fermer cette fenêtre.';
    setTimeout(() => window.close(), 600);
  } catch (e) {
    status.textContent = 'échec de l’ouverture (' + e.message + ').';
  }
}));
</script>
</body>
</html>`
