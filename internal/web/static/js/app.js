/* Lyra — SwiftUI-flavoured music client */
(function () {
  "use strict";

  const $ = (sel, root) => (root || document).querySelector(sel);
  const $$ = (sel, root) => Array.from((root || document).querySelectorAll(sel));

  /* ---------------- icons ---------------- */
  const svg = (d, o) => {
    o = o || {};
    return '<svg viewBox="0 0 24 24" fill="' + (o.fill || "none") + '" stroke="' + (o.stroke || "currentColor") +
      '" stroke-width="' + (o.w || 1.7) + '" stroke-linecap="round" stroke-linejoin="round">' + d + "</svg>";
  };
  const I = {
    home: svg('<path d="M3.5 10.6 12 3.9l8.5 6.7V20a1 1 0 0 1-1 1h-4.9v-6.2H9.4V21H4.5a1 1 0 0 1-1-1z"/>'),
    clock: svg('<circle cx="12" cy="12" r="8.5"/><path d="M12 7.5V12l3.2 2"/>'),
    music: svg('<path d="M9 18V5.5l10.5-2V16"/><circle cx="6.4" cy="18" r="2.6"/><circle cx="16.9" cy="16" r="2.6"/>'),
    disc: svg('<circle cx="12" cy="12" r="8.6"/><circle cx="12" cy="12" r="2.3"/>'),
    person: svg('<circle cx="12" cy="8" r="3.6"/><path d="M4.8 20c.6-3.7 3.6-5.7 7.2-5.7s6.6 2 7.2 5.7"/>'),
    list: svg('<path d="M4 7h11M4 12h11M4 17h7"/><circle cx="18.4" cy="16.8" r="1.2" fill="currentColor" stroke="none"/>'),
    plus: svg('<path d="M12 5.5v13M5.5 12h13"/>'),
    gear: svg('<circle cx="12" cy="12" r="3.1"/><path d="M19.4 15a1.7 1.7 0 0 0 .3 1.9l.1.1a2 2 0 1 1-2.8 2.8l-.1-.1a1.7 1.7 0 0 0-1.9-.3 1.7 1.7 0 0 0-1 1.5V21a2 2 0 1 1-4 0v-.1a1.7 1.7 0 0 0-1.1-1.6 1.7 1.7 0 0 0-1.9.4l-.1.1a2 2 0 1 1-2.8-2.8l.1-.1a1.7 1.7 0 0 0 .3-1.9 1.7 1.7 0 0 0-1.5-1H3a2 2 0 1 1 0-4h.1A1.7 1.7 0 0 0 4.7 8.5a1.7 1.7 0 0 0-.4-1.9l-.1-.1a2 2 0 1 1 2.8-2.8l.1.1a1.7 1.7 0 0 0 1.9.3H9a1.7 1.7 0 0 0 1-1.5V3a2 2 0 1 1 4 0v.1a1.7 1.7 0 0 0 1 1.5 1.7 1.7 0 0 0 1.9-.3l.1-.1a2 2 0 1 1 2.8 2.8l-.1.1a1.7 1.7 0 0 0-.3 1.9V9a1.7 1.7 0 0 0 1.5 1H21a2 2 0 1 1 0 4h-.1a1.7 1.7 0 0 0-1.5 1z"/>'),
    search: svg('<circle cx="10.8" cy="10.8" r="6.6"/><path d="m15.7 15.7 4 4"/>'),
    left: svg('<path d="m14.5 5.5-6.5 6.5 6.5 6.5"/>'),
    right: svg('<path d="m9.5 5.5 6.5 6.5-6.5 6.5"/>'),
    play: svg('<path d="M8 5.6c0-.9 1-1.4 1.7-1l9 6.4c.6.5.6 1.5 0 2l-9 6.4c-.7.4-1.7-.1-1.7-1z"/>', { fill: "currentColor", stroke: "none" }),
    pause: svg('<rect x="7" y="5.5" width="3.6" height="13" rx="1.3"/><rect x="13.4" y="5.5" width="3.6" height="13" rx="1.3"/>', { fill: "currentColor", stroke: "none" }),
    prev: svg('<path d="M18.5 6.4c0-.8-.9-1.3-1.6-.9l-7.4 5c-.6.4-.6 1.4 0 1.8l7.4 5c.7.4 1.6-.1 1.6-.9z" fill="currentColor" stroke="none"/><rect x="5.4" y="5.4" width="2.1" height="13.2" rx="1" fill="currentColor" stroke="none"/>'),
    next: svg('<path d="M5.5 6.4c0-.8.9-1.3 1.6-.9l7.4 5c.6.4.6 1.4 0 1.8l-7.4 5c-.7.4-1.6-.1-1.6-.9z" fill="currentColor" stroke="none"/><rect x="16.5" y="5.4" width="2.1" height="13.2" rx="1" fill="currentColor" stroke="none"/>'),
    shuffle: svg('<path d="M3.5 7.5h3.2c1.4 0 2.7.7 3.4 1.9l4 6.2c.7 1.2 2 1.9 3.4 1.9h2.5"/><path d="M17.2 4.9l3 2.6-3 2.6M17.2 14.4l3 2.6-3 2.6"/>'),
    repeat: svg('<path d="M6.5 6.5h9.8a3 3 0 0 1 3 3v1.2"/><path d="M17.5 17.5H7.7a3 3 0 0 1-3-3v-1.2"/><path d="M14.8 3.8l2.7 2.7-2.7 2.7M9.2 20.2l-2.7-2.7 2.7-2.7"/>'),
    repeatOne: svg('<path d="M6.5 6.5h9.8a3 3 0 0 1 3 3v1.2"/><path d="M17.5 17.5H7.7a3 3 0 0 1-3-3v-1.2"/><path d="M14.8 3.8l2.7 2.7-2.7 2.7M9.2 20.2l-2.7-2.7 2.7-2.7"/><path d="M12 10v4" stroke-width="1.4"/>'),
    volume: svg('<path d="M4 9.5h3l4-3.3v11.6l-4-3.3H4z"/><path d="M15 9c1.2 1.6 1.2 4.4 0 6M17.6 6.6c2.3 2.8 2.3 8 0 10.8"/>'),
    volumeLow: svg('<path d="M4 9.5h3l4-3.3v11.6l-4-3.3H4z"/><path d="M15 9c1.2 1.6 1.2 4.4 0 6"/>'),
    queue: svg('<path d="M4 6.5h10M4 11h10M4 15.5h6"/><path d="M15.5 15.5v5l4-2.5z" fill="currentColor" stroke="none"/>'),
    expand: svg('<path d="m6.5 14.5 5.5-5.5 5.5 5.5"/>'),
    collapse: svg('<path d="m6.5 9.5 5.5 5.5 5.5-5.5"/>'),
    heart: svg('<path d="M12 20s-7.4-4.4-7.4-9.4A4.2 4.2 0 0 1 12 7.7a4.2 4.2 0 0 1 7.4 2.9C19.4 15.6 12 20 12 20z"/>'),
    more: svg('<circle cx="5.5" cy="12" r="1.4" fill="currentColor" stroke="none"/><circle cx="12" cy="12" r="1.4" fill="currentColor" stroke="none"/><circle cx="18.5" cy="12" r="1.4" fill="currentColor" stroke="none"/>'),
    x: svg('<path d="m6 6 12 12M18 6 6 18"/>'),
    check: svg('<path d="m4.5 12.5 5 5 10-10"/>'),
    download: svg('<path d="M12 4v11M7.5 11l4.5 4.5L16.5 11M5 19.5h14"/>'),
    trash: svg('<path d="M4.5 7h15M9.5 7V4.6h5V7M6.5 7l1 12.4h9l1-12.4"/>'),
    refresh: svg('<path d="M20 12a8 8 0 1 1-2.4-5.7"/><path d="M20 4.5V9h-4.5"/>'),
    sun: svg('<circle cx="12" cy="12" r="4.2"/><path d="M12 3v1.6M12 19.4V21M3 12h1.6M19.4 12H21M5.6 5.6l1.2 1.2M17.2 17.2l1.2 1.2M18.4 5.6l-1.2 1.2M6.8 17.2l-1.2 1.2"/>'),
    moon: svg('<path d="M20 14.2A8.2 8.2 0 0 1 9.8 4 8.3 8.3 0 1 0 20 14.2z"/>'),
    folder: svg('<path d="M3.8 6.6h5.4l1.6 2h9.4v9.6a1 1 0 0 1-1 1H4.8a1 1 0 0 1-1-1z"/>'),
    note: svg('<path d="M9 18V5.5l10.5-2V16"/><circle cx="6.4" cy="18" r="2.6"/><circle cx="16.9" cy="16" r="2.6"/>'),
    edit: svg('<path d="M4.5 19.5h4L20 8a2.1 2.1 0 0 0-3-3L5.5 16.5z"/>'),
    logout: svg('<path d="M15 8.5V6a1.5 1.5 0 0 0-1.5-1.5H6A1.5 1.5 0 0 0 4.5 6v12A1.5 1.5 0 0 0 6 19.5h7.5A1.5 1.5 0 0 0 15 18v-2.5M9.5 12h10M16.5 8.8 20 12l-3.5 3.2"/>'),
    quote: svg('<path d="M4.8 5.6h14.4v9.9h-8.4l-4.2 3.1v-3.1H4.8z"/><path d="M8.4 9.3h7.2M8.4 12.2h4.6"/>'),
    tag: svg('<path d="M4.5 10.5V5.8a1.3 1.3 0 0 1 1.3-1.3h4.7c.4 0 .7.1 1 .4l7.3 7.3a1.3 1.3 0 0 1 0 1.9l-4.6 4.6a1.3 1.3 0 0 1-1.9 0l-7.3-7.3a1.4 1.4 0 0 1-.5-.9z"/><circle cx="8.6" cy="8.6" r="1.3"/>'),
    user: svg('<circle cx="12" cy="8" r="3.6"/><path d="M4.8 20c.6-3.7 3.6-5.7 7.2-5.7s6.6 2 7.2 5.7"/>')
  };

  /* ---------------- state ---------------- */
  const S = {
    user: null,
    version: "1.0.0",
    route: parseHash(),
    albums: { newest: [], frequent: [], alphabeticalByName: [] },
    artists: [],
    playlists: [],
    songs: null,
    stats: null,
    scan: null,
    queue: [],
    qi: -1,
    shuffle: false,
    repeat: "off",
    playing: false,
    current: null,
    scrobbled: false,
    quality: API.local.get("lyra.quality", "raw"),
    volume: API.local.get("lyra.volume", 0.85),
    theme: API.local.get("lyra.theme", "auto"),
    lists: {},
    listSeq: 0,
    expanded: false,
    showLyrics: API.local.get("lyra.showLyrics", window.innerWidth > 860),
    lyrics: { id: null, lines: [], synced: false, active: -1 },
    lyricsCache: {},
    lyricsManualAt: 0,
    query: "",
    searchSeq: 0,
    albumSort: API.local.get("lyra.albumSort", "newest"),
    users: []
  };

  /* ---------------- utils ---------------- */
  const esc = s => String(s === null || s === undefined ? "" : s)
    .replace(/&/g, "&amp;").replace(/</g, "&lt;").replace(/>/g, "&gt;")
    .replace(/"/g, "&quot;").replace(/'/g, "&#39;");

  function hue(seed) {
    const str = String(seed || "lyra");
    let h = 0;
    for (let i = 0; i < str.length; i++) h = (h * 31 + str.charCodeAt(i)) % 360;
    return h;
  }
  function initial(name) {
    const str = String(name || "").trim();
    if (!str) return "♪";
    const first = Array.from(str)[0];
    return first.toUpperCase();
  }
  function fmtTime(sec) {
    sec = Math.max(0, Math.round(sec || 0));
    const m = Math.floor(sec / 60), s = sec % 60;
    return m + ":" + String(s).padStart(2, "0");
  }
  function fmtLong(sec) {
    const total = Math.round(sec || 0);
    const h = Math.floor(total / 3600), m = Math.round((total % 3600) / 60);
    if (h > 0) return h + " 小时 " + m + " 分钟";
    return m + " 分钟";
  }
  function localTime(iso) {
    const d = new Date(iso);
    if (isNaN(d.getTime())) return String(iso);
    const pad = n => String(n).padStart(2, "0");
    return d.getFullYear() + "-" + pad(d.getMonth() + 1) + "-" + pad(d.getDate()) + " " +
      pad(d.getHours()) + ":" + pad(d.getMinutes());
  }
  function fmtDate(unix) {
    if (!unix) return "";
    const d = new Date(unix * 1000);
    if (isNaN(d.getTime())) return "";
    return d.getFullYear() + " 年 " + (d.getMonth() + 1) + " 月";
  }
  function greeting() {
    const h = new Date().getHours();
    if (h < 6) return "夜深了";
    if (h < 12) return "早上好";
    if (h < 18) return "下午好";
    return "晚上好";
  }
  function coverId(t) { return t.albumId || t.coverArt || ""; }

  let toastTimer = null;
  function toast(msg) {
    const node = $("#toast");
    node.textContent = msg;
    node.classList.add("show");
    clearTimeout(toastTimer);
    toastTimer = setTimeout(() => node.classList.remove("show"), 2200);
  }

  function art(id, seed, cls) {
    const h = hue(seed);
    return '<div class="art ' + (cls || "") + '" style="--h:' + h + '">' +
      (id ? '<img src="' + API.url("getCoverArt", { id: id }) + '" alt="" loading="lazy" onerror="this.remove()">' : "") +
      '<span class="art-mono">' + esc(initial(seed)) + "</span></div>";
  }

  function registerList(tracks) {
    const key = "l" + (++S.listSeq);
    S.lists[key] = tracks;
    return key;
  }

  function currentId() { return S.current ? String(S.current.id) : ""; }

  /* ---------------- theme ---------------- */
  function applyTheme() {
    const mq = window.matchMedia("(prefers-color-scheme: dark)");
    const dark = S.theme === "dark" || (S.theme === "auto" && mq.matches);
    document.documentElement.dataset.theme = dark ? "dark" : "light";
  }
  window.matchMedia("(prefers-color-scheme: dark)").addEventListener("change", applyTheme);

  /* ---------------- router ---------------- */
  function parseHash() {
    const raw = (location.hash || "").replace(/^#\/?/, "");
    if (!raw) return { name: "home", id: null };
    const [path, qs] = raw.split("?");
    const parts = path.split("/").filter(Boolean);
    return { name: parts[0] || "home", id: parts[1] || null, qs: qs || "" };
  }
  function go(name, id) {
    const target = "#/" + name + (id ? "/" + id : "");
    if (location.hash === target) { route(); return; }
    location.hash = target;
  }

  async function route() {
    const r = parseHash();
    S.route = r;
    if (r.name !== "search") S.query = "";
    renderSidebar();
    renderTopbar();
    highlightTabs();
    const c = $("#content");
    c.innerHTML = skeleton();
    c.scrollTop = 0;
    try {
      if (r.name === "home") await viewHome();
      else if (r.name === "songs") await viewSongs();
      else if (r.name === "albums") await viewAlbums();
      else if (r.name === "recent") await viewAlbums("newest", "最近添加");
      else if (r.name === "artists") await viewArtists();
      else if (r.name === "starred") await viewStarred();
      else if (r.name === "genres") await viewGenres();
      else if (r.name === "genre") await viewGenre(decodeURIComponent(r.id || ""));
      else if (r.name === "album") await viewAlbum(r.id);
      else if (r.name === "artist") await viewArtist(r.id);
      else if (r.name === "playlists") await viewPlaylists();
      else if (r.name === "playlist") await viewPlaylist(r.id);
      else if (r.name === "search") await viewSearch(r.id ? decodeURIComponent(r.id) : "");
      else if (r.name === "settings") await viewSettings();
      else await viewHome();
    } catch (err) {
      if (err.code === 40) { logout("登录状态已失效，请重新登录"); return; }
      c.innerHTML = emptyState("加载失败", err.message || "请稍后重试");
    }
    c.scrollTop = 0;
    markPlaying();
  }

  /* ---------------- shell ---------------- */
  function navItem(name, icon, label, count, id) {
    const active = S.route.name === name && (id ? String(S.route.id) === String(id) : true);
    return '<button class="nav-item' + (active ? " active" : "") + '" data-act="nav" data-to="' + name + '"' +
      (id ? ' data-id="' + id + '"' : "") + '>' + icon + '<span class="nav-pl">' + esc(label) + "</span>" +
      (count !== "" && count !== undefined && count !== null ? '<span class="count">' + count + "</span>" : "") + "</button>";
  }

  function renderSidebar() {
    if (!S.user) return;
    const pls = S.playlists.slice().sort((a, b) => a.name.localeCompare(b.name, "zh"));
    const scanning = S.scan && S.scan.scanning;
    $("#sidebar").innerHTML =
      '<div class="brand"><div class="brand-mark"></div><span class="brand-name">Lyra</span></div>' +
      '<div class="nav-group">' +
        navItem("home", I.home, "首页") +
        navItem("recent", I.clock, "最近添加") +
        navItem("starred", I.heart, "收藏") +
      "</div>" +
      '<div class="nav-label">资料库</div>' +
      '<div class="nav-group">' +
        navItem("songs", I.music, "歌曲", S.stats ? S.stats.tracks : "") +
        navItem("albums", I.disc, "专辑", S.stats ? S.stats.albums : "") +
        navItem("artists", I.person, "艺术家", S.stats ? S.stats.artists : "") +
        navItem("genres", I.tag, "流派") +
      "</div>" +
      '<div class="nav-label" style="display:flex;align-items:center;justify-content:space-between">歌单' +
        '<button class="icon-btn" data-act="new-playlist" title="新建歌单" style="width:22px;height:22px">' + I.plus + "</button></div>" +
      '<div class="nav-group" id="plList">' +
        (pls.length ? pls.map(p => navItem("playlist", I.list, p.name, "", p.id)).join("")
          : '<div style="padding:2px 10px;font-size:12px;color:var(--text-3)">还没有歌单</div>') +
      "</div>" +
      '<div class="nav-group" style="margin-top:10px">' + navItem("settings", I.gear, "设置") + "</div>" +
      '<div class="side-foot">' +
        (scanning ? '<span class="mini-scan"><span class="spinner"></span>扫描中 ' + (S.scan.count || 0) + "</span>"
          : "<span>" + (S.stats ? S.stats.tracks + " 首" : "") + "</span>") +
        '<span class="ver">v' + esc(S.version) + "</span>" +
      "</div>";
  }

  function renderTopbar() {
    const dark = document.documentElement.dataset.theme === "dark";
    $("#topbar").innerHTML =
      '<div class="nav-btns">' +
        '<button class="icon-btn" data-act="back" title="后退">' + I.left + "</button>" +
        '<button class="icon-btn" data-act="forward" title="前进">' + I.right + "</button>" +
      "</div>" +
      '<div class="topbar-title">' + esc(pageTitle()) + "</div>" +
      '<div class="searchbox">' + I.search +
        '<input id="searchInput" type="search" placeholder="搜索歌曲、专辑、艺术家" value="' + esc(S.query) + '" spellcheck="false">' +
      "</div>" +
      '<button class="icon-btn" data-act="scan-now" title="扫描音乐库">' + I.refresh + "</button>" +
      '<button class="icon-btn" data-act="toggle-theme" title="切换外观">' + (dark ? I.sun : I.moon) + "</button>" +
      '<button class="avatar" data-act="nav" data-to="settings" title="' + esc(S.user ? S.user.username : "") + '">' +
        esc(initial(S.user ? S.user.username : "L")) + "</button>";

    const input = $("#searchInput");
    input.addEventListener("input", onSearchInput);
    input.addEventListener("keydown", e => {
      if (e.key === "Enter") { e.preventDefault(); runSearch(input.value.trim()); }
    });
  }

  function pageTitle() {
    const map = {
      home: "首页", songs: "歌曲", albums: "专辑", artists: "艺术家", recent: "最近添加",
      playlists: "歌单", settings: "设置", search: "搜索", genres: "流派", starred: "收藏"
    };
    if (S.route.name === "album" || S.route.name === "artist" || S.route.name === "playlist") return "";
    return map[S.route.name] || "Lyra";
  }

  function renderTabbar() {
    const tabs = [
      ["home", I.home, "首页"],
      ["albums", I.disc, "专辑"],
      ["songs", I.music, "歌曲"],
      ["playlists", I.list, "歌单"],
      ["search", I.search, "搜索"]
    ];
    $("#tabbar").innerHTML = tabs.map(t =>
      '<button class="tab' + (S.route.name === t[0] ? " active" : "") + '" data-act="nav" data-to="' + t[0] + '">' +
        t[1] + "<span>" + t[2] + "</span></button>").join("");
  }

  function highlightTabs() {
    $$("#tabbar .tab").forEach(t => t.classList.toggle("active", t.dataset.to === S.route.name));
  }

  function skeleton() {
    let cards = "";
    for (let i = 0; i < 6; i++) {
      cards += '<div><div class="skel" style="aspect-ratio:1;margin-bottom:10px"></div>' +
        '<div class="skel" style="height:12px;width:70%;margin-bottom:6px"></div>' +
        '<div class="skel" style="height:10px;width:45%"></div></div>';
    }
    return '<div class="page-head"><div class="skel" style="height:34px;width:220px"></div></div>' +
      '<div class="card-grid">' + cards + "</div>";
  }

  function emptyState(title, desc, action) {
    return '<div class="empty">' + I.note + "<h3>" + esc(title) + "</h3><p>" + esc(desc || "") + "</p>" +
      (action || "") + "</div>";
  }

  /* ---------------- data ---------------- */
  async function loadCore() {
    const [stats, pls, artists] = await Promise.all([
      API.stats().catch(() => null),
      API.call("getPlaylists").catch(() => null),
      API.call("getArtists").catch(() => null)
    ]);
    if (artists && artists.artists) {
      S.artists = [];
      (artists.artists.index || []).forEach(g => (g.artist || []).forEach(a => S.artists.push(a)));
    }
    if (stats) { S.stats = stats; S.scan = stats.scan || S.scan; }
    if (pls) S.playlists = (pls.playlists && pls.playlists.playlist) || [];
    S.version = (await API.versionInfo().catch(() => null) || {}).version || S.version;
    const me = await API.call("getUser").catch(() => null);
    if (me) S.user = Object.assign({}, S.user, me.user);
  }

  async function loadSongs(force) {
    if (S.songs && !force) return S.songs;
    const res = await API.call("getAllSongs", { limit: 0 }).catch(() => null);
    S.songs = (res && res.allSongs && res.allSongs.song) || [];
    return S.songs;
  }

  async function loadAlbums(type) {
    const res = await API.call("getAlbumList2", { type: type, size: 120 });
    const albums = (res.albumList2 && res.albumList2.album) || [];
    S.albums[type] = albums;
    return albums;
  }

  /* ---------------- views ---------------- */
  function albumCard(a) {
    return '<div class="card" role="button" tabindex="0" data-act="open-album" data-id="' + a.id + '">' +
      '<div class="card-art">' + art(a.id, a.name + a.artist) +
        '<button class="card-play" data-act="play-album" data-id="' + a.id + '" title="播放">' + I.play + "</button>" +
      "</div>" +
      '<div class="card-title">' + esc(a.name) + "</div>" +
      '<div class="card-sub">' + esc(a.artist || "未知艺术家") + (a.year ? " · " + a.year : "") + "</div>" +
    "</div>";
  }

  function trackList(tracks, opts) {
    opts = opts || {};
    if (!tracks.length) return emptyState("没有曲目", opts.emptyText || "换个筛选条件试试");
    const key = registerList(tracks);
    return '<div class="tracklist">' + tracks.map((t, i) =>
      '<div class="track" role="button" tabindex="0" data-act="play-track" data-list="' + key + '" data-idx="' + i +
        '" data-track-id="' + t.id + '">' +
        '<div class="track-idx"><span class="num">' + (i + 1) + "</span>" +
          '<span class="play-glyph">' + I.play + "</span>" +
          '<span class="eq"><i></i><i></i><i></i></span></div>' +
        art(coverId(t), t.album || t.title) +
        '<div class="track-main"><div class="track-title">' + esc(t.title) + "</div>" +
          '<div class="track-sub">' + esc(t.artist) + (t.suffix ? " · " + esc(t.suffix.toUpperCase()) : "") + "</div></div>" +
        '<div class="track-album">' + esc(t.album || "") + "</div>" +
        '<div class="track-time">' + fmtTime(t.duration) + "</div>" +
        '<div class="track-actions">' +
          '<button class="like' + (t.starred ? " on" : "") + '" data-act="star" data-id="' + t.id + '" title="收藏">' + I.heart + "</button>" +
          '<button class="icon-btn" data-act="track-menu" data-id="' + t.id + '" data-idx="' + i + '" title="更多">' + I.more + "</button>" +
        "</div>" +
      "</div>").join("") + "</div>";
  }

  async function viewHome() {
    const [newest, frequent] = await Promise.all([
      loadAlbums("newest").catch(() => []),
      loadAlbums("frequent").catch(() => [])
    ]);
    const st = S.stats || { tracks: 0, albums: 0, artists: 0, lossless: 0, duration: 0 };
    const mosaic = newest.length > 1 ? newest.slice(0, 4).map(a => art(a.id, a.name + a.artist)).join("") : "";
    const heroes = newest.slice(0, 6).map(albumCard).join("");
    const frequentCards = frequent.slice(0, 12).map(albumCard).join("");
    const artistChips = S.artists.length
      ? S.artists.slice(0, 10).map(a =>
        '<button class="chip" data-act="open-artist" data-id="' + a.id + '">' + esc(a.name) + "</button>").join("")
      : '<span class="card-sub">还没有艺术家</span>';

    $("#content").innerHTML =
      '<div class="page-head"><div class="page-eyebrow">' + greeting() + "，" + esc(S.user ? S.user.username : "") + "</div>" +
        '<h1 class="page-title">你的音乐库</h1>' +
        '<p class="page-sub">' + st.tracks + " 首歌曲 · " + st.albums + " 张专辑 · " + st.artists + " 位艺术家" +
        (st.duration ? " · " + fmtLong(st.duration) : "") + "</p></div>" +
      '<section class="hero"><div>' +
        '<div class="hero-eyebrow">你的收藏 · ' + (st.lossless || 0) + " 首无损</div>" +
        '<div class="hero-title">随机播放全部收藏</div>' +
        '<div class="hero-sub">让 Lyra 从你的曲库中挑一首</div>' +
        '<div class="hero-actions">' +
          '<button class="btn solid" data-act="play-random">' + I.play + "随机播放</button>" +
          '<button class="btn ghost" data-act="nav" data-to="songs">全部歌曲</button>' +
        "</div></div>" +
        (mosaic ? '<div class="hero-mosaic">' + mosaic + "</div>" :
          '<div class="hero-stats"><div><b>' + st.tracks + "</b><span>曲目</span></div>" +
          "<div><b>" + st.albums + "</b><span>专辑</span></div>" +
          "<div><b>" + (st.lossless || 0) + "</b><span>无损</span></div></div>") +
      "</section>" +
      (heroes ? '<section class="section"><div class="section-head"><h2 class="section-title">最近添加</h2>' +
        '<button class="section-more" data-act="nav" data-to="recent">查看全部</button></div>' +
        '<div class="rail">' + heroes + "</div></section>" : "") +
      (frequentCards ? '<section class="section"><div class="section-head"><h2 class="section-title">常听专辑</h2></div>' +
        '<div class="rail">' + frequentCards + "</div></section>" : "") +
      '<section class="section"><div class="section-head"><h2 class="section-title">艺术家</h2>' +
        '<button class="section-more" data-act="nav" data-to="artists">全部</button></div>' +
        '<div class="chips">' + artistChips + "</div></section>" +
      (st.tracks === 0 ? emptyState("音乐库是空的", "把音乐放进挂载目录，然后点击右上角的刷新按钮开始扫描。",
        '<button class="btn" data-act="scan-now">立即扫描</button>') : "");
  }

  async function viewSongs() {
    const songs = await loadSongs();
    const key = registerList(songs);
    const shown = Math.min(songs.length, S.songsShown || 400);
    $("#content").innerHTML =
      '<div class="page-head"><div class="page-eyebrow">资料库</div><h1 class="page-title">歌曲</h1>' +
        '<p class="page-sub">' + songs.length + " 首歌曲" +
        (S.stats && S.stats.duration ? " · " + fmtLong(S.stats.duration) : "") + "</p>" +
        '<div class="detail-actions">' +
          '<button class="btn solid" data-act="play-list" data-list="' + key + '" data-idx="0">' + I.play + "播放全部</button>" +
          '<button class="btn ghost" data-act="shuffle-list" data-list="' + key + '">' + I.shuffle + "随机播放</button>" +
        "</div></div>" +
      (songs.length ? trackList(songs.slice(0, shown)) +
        (shown < songs.length ? '<div style="text-align:center;padding:22px"><button class="btn" data-act="songs-more">显示更多（剩余 ' +
          (songs.length - shown) + " 首）</button></div>" : "")
        : emptyState("还没有歌曲", "添加音乐文件后扫描即可出现在这里。", '<button class="btn" data-act="scan-now">立即扫描</button>'));
  }

  async function viewAlbums(sort, title) {
    const type = sort || S.albumSort || "newest";
    S.albumSort = type;
    const albums = await loadAlbums(type);
    const chips = [
      ["newest", "最近添加"], ["alphabeticalByName", "按名称"], ["alphabeticalByArtist", "按艺术家"],
      ["frequent", "常听"], ["random", "随机"]
    ].map(c => '<button class="chip' + (c[0] === type ? " on" : "") + '" data-act="album-sort" data-sort="' + c[0] + '">' +
      c[1] + "</button>").join("");

    $("#content").innerHTML =
      '<div class="page-head"><div class="page-eyebrow">资料库</div><h1 class="page-title">' +
        esc(title || "专辑") + "</h1>" +
        '<p class="page-sub">' + albums.length + " 张专辑</p></div>" +
      '<div class="chips">' + chips + "</div>" +
      (albums.length ? '<div class="card-grid">' + albums.map(albumCard).join("") + "</div>"
        : emptyState("没有专辑", "扫描完成后专辑会显示在这里。"));
  }

  async function viewArtists() {
    if (!S.artists.length) {
      const res = await API.call("getArtists");
      const groups = (res.artists && res.artists.index) || [];
      S.artists = [];
      groups.forEach(g => (g.artist || []).forEach(a => S.artists.push(a)));
    }
    const artists = S.artists;
    $("#content").innerHTML =
      '<div class="page-head"><div class="page-eyebrow">资料库</div><h1 class="page-title">艺术家</h1>' +
        '<p class="page-sub">' + artists.length + " 位艺术家</p></div>" +
      (artists.length ? '<div class="list-rows">' + artists.map(a =>
        '<button class="row" data-act="open-artist" data-id="' + a.id + '">' +
          '<div class="mono-avatar" style="--h:' + hue(a.name) + '">' + esc(initial(a.name)) + "</div>" +
          '<div class="row-main"><div class="row-title">' + esc(a.name) + "</div>" +
            '<div class="row-sub">' + (a.albumCount || 0) + " 张专辑 · " + (a.songCount || 0) + " 首歌</div></div>" +
          '<div class="row-chev">' + I.right + "</div></button>").join("") + "</div>"
        : emptyState("没有艺术家", "扫描音乐库后自动归类。"));
  }

  async function viewStarred() {
    const res = await API.call("getStarred2");
    const r = res.starred2 || {};
    const albums = r.album || [], songs = r.song || [], artists = r.artist || [];
    $("#content").innerHTML =
      '<div class="page-head"><div class="page-eyebrow">你的收藏</div><h1 class="page-title">收藏</h1>' +
        '<p class="page-sub">' + albums.length + " 张专辑 · " + songs.length + " 首歌曲 · " + artists.length + " 位艺术家</p></div>" +
      (albums.length ? '<section class="section"><div class="section-head"><h2 class="section-title">专辑</h2></div>' +
        '<div class="rail">' + albums.map(albumCard).join("") + "</div></section>" : "") +
      (artists.length ? '<section class="section"><div class="section-head"><h2 class="section-title">艺术家</h2></div>' +
        '<div class="chips">' + artists.map(a =>
          '<button class="chip" data-act="open-artist" data-id="' + a.id + '">' + esc(a.name) + "</button>").join("") +
        "</div></section>" : "") +
      (songs.length ? '<section class="section"><div class="section-head"><h2 class="section-title">歌曲</h2></div>' +
        trackList(songs) + "</section>" : "") +
      (!albums.length && !songs.length && !artists.length
        ? emptyState("还没有收藏", "在歌曲或专辑上点击心形图标即可收藏。") : "");
  }

  async function viewGenres() {
    const res = await API.call("getGenres");
    const genres = (res.genres && res.genres.genre) || [];
    $("#content").innerHTML =
      '<div class="page-head"><div class="page-eyebrow">资料库</div><h1 class="page-title">流派</h1>' +
        '<p class="page-sub">' + genres.length + " 种流派</p></div>" +
      (genres.length ? '<div class="list-rows">' + genres.map(g =>
        '<button class="row" data-act="open-genre" data-name="' + esc(g.value) + '">' +
          '<div class="mono-avatar" style="--h:' + hue(g.value) + '">' + esc(initial(g.value)) + "</div>" +
          '<div class="row-main"><div class="row-title">' + esc(g.value) + "</div>" +
            '<div class="row-sub">' + g.songCount + " 首歌 · " + g.albumCount + " 张专辑</div></div>" +
          '<div class="row-chev">' + I.right + "</div></button>").join("") + "</div>"
        : emptyState("没有流派", "曲目标签中包含流派信息后会自动归类。"));
  }

  async function viewGenre(name) {
    const res = await API.call("getSongsByGenre", { genre: name, count: 500 });
    const songs = (res.songsByGenre && res.songsByGenre.song) || [];
    const key = registerList(songs);
    $("#content").innerHTML =
      '<div class="page-head"><div class="page-eyebrow">流派</div><h1 class="page-title">' + esc(name) + "</h1>" +
        '<p class="page-sub">' + songs.length + " 首歌曲</p>" +
        '<div class="detail-actions">' +
          (songs.length ? '<button class="btn solid" data-act="play-list" data-list="' + key + '" data-idx="0">' + I.play + "播放全部</button>" +
            '<button class="btn ghost" data-act="shuffle-list" data-list="' + key + '">' + I.shuffle + "随机播放</button>" : "") +
        "</div></div>" +
      (songs.length ? trackList(songs) : emptyState("没有曲目", "该流派下暂无歌曲"));
  }

  async function viewAlbum(id) {
    const res = await API.call("getAlbum", { id: id });
    const album = res.album;
    const songs = album.song || [];
    const key = registerList(songs);
    $("#content").innerHTML =
      '<div class="detail">' +
        '<div class="detail-art">' + art(album.id, album.name + album.artist) + "</div>" +
        '<div class="detail-meta"><div class="detail-kind">专辑</div>' +
          '<h1 class="detail-title">' + esc(album.name) + "</h1>" +
          '<div class="detail-sub"><button class="link"' +
            ' data-act="open-artist" data-id="' + album.artistId + '">' + esc(album.artist) + "</button>" +
            (album.year ? '<span class="dot"></span><span>' + album.year + "</span>" : "") +
            '<span class="dot"></span><span>' + songs.length + " 首</span>" +
            (album.duration ? '<span class="dot"></span><span>' + fmtLong(album.duration) + "</span>" : "") +
          "</div>" +
          '<div class="detail-actions">' +
            '<button class="btn solid" data-act="play-list" data-list="' + key + '" data-idx="0">' + I.play + "播放</button>" +
            '<button class="btn ghost" data-act="shuffle-list" data-list="' + key + '">' + I.shuffle + "随机播放</button>" +
            '<button class="icon-btn" data-act="album-menu" data-id="' + album.id + '" title="更多">' + I.more + "</button>" +
          "</div></div>" +
      "</div>" +
      trackList(songs, { emptyText: "这张专辑还没有曲目" });
  }

  async function viewArtist(id) {
    const res = await API.call("getArtist", { id: id });
    const artist = res.artist;
    const albums = artist.album || [];
    $("#content").innerHTML =
      '<div class="detail">' +
        '<div class="detail-art round"><div class="mono-avatar" style="--h:' + hue(artist.name) +
          ';width:100%;height:100%;font-size:64px;border-radius:50%">' + esc(initial(artist.name)) + "</div></div>" +
        '<div class="detail-meta"><div class="detail-kind">艺术家</div>' +
          '<h1 class="detail-title">' + esc(artist.name) + "</h1>" +
          '<div class="detail-sub"><span>' + albums.length + " 张专辑</span><span class=\"dot\"></span><span>" +
            (artist.songCount || 0) + " 首歌</span></div>" +
          '<div class="detail-actions">' +
            (albums.length ? '<button class="btn solid" data-act="play-artist" data-id="' + id + '">' + I.play + "播放全部</button>" : "") +
          "</div></div>" +
      "</div>" +
      (albums.length ? '<div class="card-grid">' + albums.map(albumCard).join("") + "</div>"
        : emptyState("没有专辑", "该艺术家下暂无专辑"));
  }

  async function viewPlaylists() {
    if (!S.playlists.length) {
      const res = await API.call("getPlaylists").catch(() => null);
      S.playlists = (res && res.playlists.playlist) || [];
    }
    $("#content").innerHTML =
      '<div class="page-head"><div class="page-eyebrow">你的收藏</div><h1 class="page-title">歌单</h1>' +
        '<p class="page-sub">' + S.playlists.length + ' 个歌单</p>' +
        '<div class="detail-actions"><button class="btn solid" data-act="new-playlist">' + I.plus + "新建歌单</button></div></div>" +
      (S.playlists.length ? '<div class="card-grid">' + S.playlists.map(p =>
        '<div class="card" role="button" tabindex="0" data-act="open-playlist" data-id="' + p.id + '">' +
          '<div class="card-art">' + playlistCover(p) + "</div>" +
          '<div class="card-title">' + esc(p.name) + "</div>" +
          '<div class="card-sub">' + (p.songCount || 0) + " 首歌" + (p.owner ? " · " + esc(p.owner) : "") + "</div></div>").join("") + "</div>"
        : emptyState("还没有歌单", "创建歌单来整理你喜欢的歌曲。",
          '<button class="btn" data-act="new-playlist">新建歌单</button>'));
  }

  function playlistCover(p) {
    const h = hue(p.name + p.id);
    return '<div class="art" style="--h:' + h + ';display:grid;place-items:center;' +
      'background:linear-gradient(150deg,hsl(' + h + ' 68% 58%),hsl(' + ((h + 48) % 360) + ' 70% 46%))">' +
      '<svg viewBox="0 0 24 24" fill="none" stroke="rgba(255,255,255,.92)" stroke-width="1.5" ' +
      'stroke-linecap="round" style="width:38%;height:38%"><path d="M4 7h11M4 12h11M4 17h7"/>' +
      '<circle cx="18.5" cy="16.5" r="1.4" fill="rgba(255,255,255,.92)" stroke="none"/></svg></div>';
  }

  async function viewPlaylist(id) {
    const res = await API.call("getPlaylist", { id: id });
    const p = res.playlist;
    const tracks = p.entry || [];
    const key = registerList(tracks);
    const owner = p.owner || "";
    S.playlistId = id;
    const editable = S.user && (S.user.adminRole || S.user.username === owner);
    $("#content").innerHTML =
      '<div class="detail">' +
        '<div class="detail-art">' + playlistCover(p) + "</div>" +
        '<div class="detail-meta"><div class="detail-kind">歌单</div>' +
          '<h1 class="detail-title">' + esc(p.name) + "</h1>" +
          '<div class="detail-sub"><span>' + tracks.length + " 首</span>" +
            (p.duration ? '<span class="dot"></span><span>' + fmtLong(p.duration) + "</span>" : "") +
            (owner ? '<span class="dot"></span><span>' + esc(owner) + "</span>" : "") + "</div>" +
          '<div class="detail-actions">' +
            '<button class="btn solid" data-act="play-list" data-list="' + key + '" data-idx="0">' + I.play + "播放</button>" +
            '<button class="btn ghost" data-act="shuffle-list" data-list="' + key + '">' + I.shuffle + "随机播放</button>" +
            (editable ? '<button class="icon-btn" data-act="playlist-menu" data-id="' + id + '" title="更多">' + I.more + "</button>" : "") +
          "</div></div>" +
      "</div>" +
      (tracks.length ? trackList(tracks) : emptyState("歌单是空的", "在歌曲的菜单中选择「添加到歌单」。"));
  }

  async function viewSearch(q) {
    S.query = q;
    const input = $("#searchInput");
    if (input && input.value !== q) input.value = q;
    if (!q) {
      $("#content").innerHTML = '<div class="page-head"><div class="page-eyebrow">搜索</div>' +
        '<h1 class="page-title">找点想听的</h1><p class="page-sub">歌曲、专辑、艺术家都可以</p></div>' +
        emptyState("输入关键词开始搜索", "支持中文与英文，结果按类型分组展示。");
      return;
    }
    const res = await API.call("search3", { query: q, artistCount: 10, albumCount: 20, songCount: 60 });
    const r = res.searchResult3 || {};
    const artists = r.artist || [], albums = r.album || [], songs = r.song || [];
    $("#content").innerHTML =
      '<div class="page-head"><div class="page-eyebrow">搜索</div><h1 class="page-title">“' + esc(q) + "”</h1>" +
        '<p class="page-sub">' + (artists.length + albums.length + songs.length) + " 个结果</p></div>" +
      (artists.length ? '<section class="section"><div class="section-title" style="margin-bottom:10px">艺术家</div>' +
        '<div class="list-rows">' + artists.map(a =>
          '<button class="row" data-act="open-artist" data-id="' + a.id + '">' +
            '<div class="mono-avatar" style="--h:' + hue(a.name) + '">' + esc(initial(a.name)) + "</div>" +
            '<div class="row-main"><div class="row-title">' + esc(a.name) + "</div>" +
            '<div class="row-sub">' + (a.albumCount || 0) + " 张专辑</div></div></button>").join("") + "</div></section>" : "") +
      (albums.length ? '<section class="section"><div class="section-title" style="margin-bottom:12px">专辑</div>' +
        '<div class="card-grid">' + albums.map(albumCard).join("") + "</div></section>" : "") +
      (songs.length ? '<section class="section"><div class="section-title" style="margin-bottom:8px">歌曲</div>' +
        trackList(songs) + "</section>" : "") +
      (!artists.length && !albums.length && !songs.length ? emptyState("没有找到相关结果", "换个关键词试试") : "");
  }

  async function viewSettings() {
    const st = S.stats || { tracks: 0, albums: 0, artists: 0, playlists: 0, duration: 0, lossless: 0 };
    const scan = S.scan || {};
    const users = S.user && S.user.adminRole ? await API.call("getUsers").then(r => r.users.user || []).catch(() => []) : [];
    S.users = users;
    const qualityOpts = [["raw", "原始音质（直通）"], ["mp3-320", "转码 320 kbps"], ["mp3-192", "转码 192 kbps"], ["mp3-128", "转码 128 kbps"]];
    const themeOpts = [["auto", "跟随系统"], ["light", "浅色"], ["dark", "深色"]];
    const origin = location.origin;

    $("#content").innerHTML =
      '<div class="page-head"><div class="page-eyebrow">Lyra</div><h1 class="page-title">设置</h1>' +
        '<p class="page-sub">服务器 v' + esc(S.version) + " · " + esc(S.user ? S.user.username : "") + "</p></div>" +
      '<div class="settings">' +
        '<div class="setting-group"><h3>音乐库</h3>' +
          '<div class="setting-row"><div class="s-main"><div class="s-title">曲库概况</div>' +
            '<div class="s-desc">' + st.tracks + " 首歌曲 · " + st.albums + " 张专辑 · " + st.artists + " 位艺术家</div></div></div>" +
          '<div class="setting-row"><div class="s-main"><div class="s-title">收藏规模</div>' +
            '<div class="s-desc">' + fmtLong(st.duration) + " · " + (st.lossless || 0) + " 首无损</div></div></div>" +
          '<div class="setting-row"><div class="s-main"><div class="s-title">扫描</div>' +
            '<div class="s-desc">' + (scan.scanning ? "正在扫描 · 已处理 " + (scan.count || 0) + " 个文件"
              : (scan.lastScan ? "上次扫描 " + localTime(scan.lastScan) : "尚未扫描")) + "</div></div>" +
            '<button class="btn sm" data-act="scan-now">立即扫描</button></div>' +
        "</div>" +
        '<div class="setting-group"><h3>播放</h3>' +
          '<div class="setting-row"><div class="s-main"><div class="s-title">音质</div>' +
            '<div class="s-desc">原始音质直通无损文件；转码可在弱网下节省带宽</div></div>' +
            '<select data-set="quality">' + qualityOpts.map(o =>
              '<option value="' + o[0] + '"' + (S.quality === o[0] ? " selected" : "") + ">" + o[1] + "</option>").join("") +
            "</select></div>" +
        "</div>" +
        '<div class="setting-group"><h3>外观</h3>' +
          '<div class="setting-row"><div class="s-main"><div class="s-title">主题</div>' +
            '<div class="s-desc">自动跟随系统深浅色</div></div>' +
            '<select data-set="theme">' + themeOpts.map(o =>
              '<option value="' + o[0] + '"' + (S.theme === o[0] ? " selected" : "") + ">" + o[1] + "</option>").join("") +
            "</select></div>" +
        "</div>" +
        '<div class="setting-group"><h3>账号</h3>' +
          '<div class="setting-row"><div class="s-main"><div class="s-title">' + esc(S.user ? S.user.username : "") + "</div>" +
            '<div class="s-desc">' + (S.user && S.user.adminRole ? "管理员" : "普通用户") + "</div></div>" +
            '<button class="btn sm" data-act="change-password">修改密码</button></div>' +
          (S.user && S.user.adminRole ? '<div class="setting-row"><div class="s-main"><div class="s-title">用户管理</div>' +
            '<div class="s-desc">' + users.length + " 个账号</div></div>" +
            '<button class="btn sm" data-act="new-user">新增用户</button></div>' : "") +
          '<div class="setting-row"><div class="s-main"><div class="s-title">退出登录</div>' +
            '<div class="s-desc">清除本机保存的凭据</div></div>' +
            '<button class="btn sm danger" data-act="logout">退出</button></div>' +
        "</div>" +
        (S.user && S.user.adminRole && users.length ? '<div class="setting-group"><h3>用户</h3>' +
          users.map(u => '<div class="setting-row"><div class="s-main"><div class="s-title">' + esc(u.username) +
            (u.adminRole ? ' <span class="user-pill">管理员</span>' : "") + "</div>" +
            '<div class="s-desc">' + esc(u.email || "未设置邮箱") + "</div></div>" +
            '<button class="icon-btn" data-act="reset-user" data-name="' + esc(u.username) + '" title="重设密码">' + I.edit + "</button>" +
            (u.username === (S.user && S.user.username) ? "" :
              '<button class="icon-btn" data-act="delete-user" data-name="' + esc(u.username) + '" title="删除">' + I.trash + "</button>") +
            "</div>").join("") + "</div>" : "") +
        '<div class="setting-group"><h3>客户端接入</h3>' +
          '<div class="setting-row"><div class="s-main"><div class="s-title">服务器地址</div>' +
            '<div class="s-desc" style="font-family:var(--font-mono)">' + esc(origin) + "</div></div>" +
            '<button class="btn sm" data-act="copy-origin">复制</button></div>' +
          '<div class="setting-row"><div class="s-main"><div class="s-title">Subsonic 协议</div>' +
            '<div class="s-desc">在音流、Symfonium、play:Sub 等客户端中添加此地址，使用相同账号密码登录。</div></div></div>' +
        "</div>" +
        '<div class="setting-group"><h3>关于</h3>' +
          '<div class="setting-row"><div class="s-main"><div class="s-title">Lyra</div>' +
            '<div class="s-desc">轻量自托管音乐服务器 · 版本 ' + esc(S.version) + "</div></div>" +
            '<span class="s-val">' + esc(origin.replace(/^https?:\/\//, "")) + "</span></div>" +
        "</div>" +
      "</div>";
  }

  /* ---------------- player ---------------- */
  const audio = $("#audio");
  audio.volume = S.volume;
  let pendingSeek = 0;
  let restoreQuiet = false;

  function streamURL(t) {
    if (S.quality === "raw") return API.url("stream", { id: t.id, format: "raw" });
    const br = S.quality.split("-")[1] || "192";
    return API.url("stream", { id: t.id, format: "mp3", maxBitRate: br });
  }

  function normalizeQueue(list) {
    return list.map(t => ({
      id: String(t.id), title: t.title || "未知曲目", artist: t.artist || "",
      album: t.album || "", albumId: t.albumId || t.coverArt || "",
      duration: Number(t.duration) || 0, suffix: t.suffix || "",
      bitRate: Number(t.bitRate) || 0, starred: !!t.starred,
      artistId: t.artistId || ""
    }));
  }

  function playTracks(list, index) {
    if (!list || !list.length) return;
    S.queue = normalizeQueue(list);
    S.qi = Math.max(0, Math.min(index || 0, S.queue.length - 1));
    playCurrent();
  }

  function saveQueue() {
    if (!S.current || !S.queue.length) return;
    API.local.set("lyra.player", { queue: S.queue, qi: S.qi });
  }

  function savePos(pos) {
    if (!S.current) return;
    API.local.set("lyra.pos", {
      id: S.current.id,
      pos: Math.max(0, pos !== undefined ? Number(pos) || 0 : (audio.currentTime || 0))
    });
  }

  function restorePlayer() {
    const saved = API.local.get("lyra.player", null);
    if (!saved || !Array.isArray(saved.queue) || !saved.queue.length) return;
    const valid = saved.queue.filter(t => t && t.id !== null && t.id !== undefined && t.id !== "");
    if (!valid.length) return;
    const queue = normalizeQueue(valid);
    const qi = Math.max(0, Math.min(Number(saved.qi) || 0, queue.length - 1));
    S.queue = queue;
    S.qi = qi;
    S.current = queue[qi];
    const pos = API.local.get("lyra.pos", null);
    pendingSeek = pos && String(pos.id) === String(S.current.id) ? Math.max(0, Number(pos.pos) || 0) : 0;
    restoreQuiet = true;
    audio.src = streamURL(S.current);
    updateMediaSession();
  }

  function playCurrent() {
    const t = S.queue[S.qi];
    if (!t) return;
    S.current = t;
    S.scrobbled = false;
    pendingSeek = 0;
    restoreQuiet = false;
    audio.src = streamURL(t);
    audio.play().catch(err => {
      if (err.name !== "AbortError") toast("播放失败：" + err.message);
    });
    renderPlaybar();
    renderNowPlaying();
    updateMediaSession();
    markPlaying();
    saveQueue();
    savePos(0);
  }

  function markPlaying() {
    const cid = currentId();
    $$(".track").forEach(row => row.classList.toggle("playing", row.dataset.trackId === cid));
    document.body.classList.toggle("audio-playing", S.playing);
  }

  function nextIndex(auto) {
    if (!S.queue.length) return -1;
    if (auto && S.repeat === "one") return S.qi;
    if (S.shuffle && S.queue.length > 1) {
      let n = S.qi;
      while (n === S.qi) n = Math.floor(Math.random() * S.queue.length);
      return n;
    }
    if (S.qi + 1 < S.queue.length) return S.qi + 1;
    if (S.repeat === "all") return 0;
    return -1;
  }

  function playNext(auto) {
    const n = nextIndex(auto);
    if (n < 0) {
      S.playing = false;
      audio.pause();
      audio.currentTime = 0;
      savePos(0);
      renderPlaybar();
      return;
    }
    S.qi = n;
    playCurrent();
  }

  function playPrev() {
    if (audio.currentTime > 3) { audio.currentTime = 0; return; }
    if (!S.queue.length) return;
    if (S.shuffle) { playNext(false); return; }
    S.qi = S.qi - 1 < 0 ? S.queue.length - 1 : S.qi - 1;
    playCurrent();
  }

  function togglePlay() {
    if (!S.current) {
      if (S.queue.length) {
        if (!(S.qi >= 0 && S.qi < S.queue.length)) S.qi = 0;
        playCurrent();
        return;
      }
      playRandom();
      return;
    }
    if (audio.paused) {
      restoreQuiet = false;
      if (!audio.src || audio.error) audio.src = streamURL(S.current);
      audio.play().catch(() => toast("无法播放该文件"));
    } else audio.pause();
  }

  async function playRandom() {
    const res = await API.call("getRandomSongs", { size: 100 }).catch(() => null);
    const songs = (res && res.randomSongs && res.randomSongs.song) || [];
    if (!songs.length) { toast("音乐库还没有歌曲"); return; }
    S.shuffle = false;
    playTracks(songs, 0);
    toast("已开始随机播放");
  }

  function renderPlaybar() {
    const t = S.current;
    const muted = S.volume === 0;
    $("#playbar").innerHTML =
      '<div class="pb-left">' +
        '<div class="pb-art" data-act="expand">' +
          (t ? art(t.albumId, t.album || t.title) : '<div class="art-empty">' + I.note + "</div>") + "</div>" +
        '<div class="pb-meta"><div class="pb-title">' + esc(t ? t.title : "还没有播放") + "</div>" +
          '<div class="pb-sub">' + esc(t ? t.artist : "选择一首歌开始") + "</div></div>" +
        (t ? '<button class="like' + (t.starred ? " on" : "") + '" data-act="star" data-id="' + t.id + '">' + I.heart + "</button>" : "") +
      "</div>" +
      '<div class="pb-center">' +
        '<div class="pb-controls">' +
          '<button class="ctl' + (S.shuffle ? " on" : "") + '" data-act="toggle-shuffle" title="随机播放">' + I.shuffle + "</button>" +
          '<button class="ctl" data-act="prev" title="上一首">' + I.prev + "</button>" +
          '<button class="ctl play" data-act="toggle-play" title="播放/暂停">' + (S.playing ? I.pause : I.play) + "</button>" +
          '<button class="ctl" data-act="next" title="下一首">' + I.next + "</button>" +
          '<button class="ctl' + (S.repeat !== "off" ? " on" : "") + '" data-act="toggle-repeat" title="循环">' +
            (S.repeat === "one" ? I.repeatOne : I.repeat) + "</button>" +
        "</div>" +
        '<div class="pb-progress"><span class="time cur">0:00</span>' +
          '<input class="range" type="range" min="0" max="1000" value="0" step="1" data-act="seek">' +
          '<span class="time right dur">' + (t ? fmtTime(t.duration) : "0:00") + "</span></div>" +
      "</div>" +
      '<div class="pb-right">' +
        '<button class="ctl" data-act="toggle-queue" title="播放队列">' + I.queue + "</button>" +
        '<div class="vol">' + (muted ? I.volumeLow : I.volume) +
          '<input class="range" type="range" min="0" max="100" value="' + Math.round(S.volume * 100) + '" data-act="volume">' +
        "</div>" +
        '<button class="ctl" data-act="expand" title="全屏播放">' + I.expand + "</button>" +
      "</div>";
    syncPlaybar();
  }

  function syncPlaybar() {
    const bar = $("#playbar");
    if (!bar) return;
    const playBtn = bar.querySelector(".ctl.play");
    if (playBtn) playBtn.innerHTML = S.playing ? I.pause : I.play;
    const cur = bar.querySelector(".time.cur");
    const dur = bar.querySelector(".time.dur");
    if (cur) cur.textContent = fmtTime(audio.currentTime || 0);
    if (dur) dur.textContent = fmtTime(audio.duration && !isNaN(audio.duration) ? audio.duration : (S.current ? S.current.duration : 0));
    const rng = bar.querySelector('.pb-progress input[type="range"]');
    if (rng && !rng.dataset.dragging) {
      const total = audio.duration || (S.current ? S.current.duration : 0) || 1;
      const pct = Math.min(100, (audio.currentTime || 0) / total * 100);
      rng.value = String(Math.round(pct * 10));
      rng.style.setProperty("--pct", pct + "%");
    }
    if (S.expanded) syncNowPlaying();
  }

  function renderNowPlaying() {
    const t = S.current;
    const node = $("#nowplaying");
    if (!t) {
      node.innerHTML = "";
      return;
    }
    const cover = t.albumId ? API.url("getCoverArt", { id: t.albumId }) : "";
    node.classList.toggle("is-playing", S.playing);
    node.classList.toggle("lyrics-mode", !!S.showLyrics);
    node.classList.toggle("lyrics-off", !S.showLyrics);
    node.innerHTML =
      '<div class="np-bg"' + (cover ? ' style="background-image:url(\'' + cover + '\')"' : "") + "></div>" +
      '<div class="np-inner">' +
        '<div class="np-top">' +
          '<button class="icon-btn" data-act="collapse" title="收起">' + I.collapse + "</button>" +
          "<span>正在播放</span>" +
          '<div class="np-top-actions">' +
            '<button class="icon-btn' + (S.showLyrics ? " active" : "") + '" data-act="toggle-lyrics" title="歌词">' + I.quote + "</button>" +
            '<button class="icon-btn" data-act="toggle-queue" title="队列">' + I.queue + "</button>" +
          "</div>" +
        "</div>" +
        '<div class="np-body">' +
          '<div class="np-stage">' +
            '<div class="np-aura"></div>' +
            '<div class="np-vinyl"></div>' +
            '<div class="np-art">' + art(t.albumId, t.album || t.title) + "</div>" +
          "</div>" +
          '<div class="np-side">' +
            '<div class="np-kind">' + esc(S.quality === "raw" ? "原始音质" : "转码 " + S.quality.split("-")[1] + " kbps") + "</div>" +
            '<h2 class="np-title">' + esc(t.title) + "</h2>" +
            '<div class="np-sub"><div class="np-artist">' + esc(t.artist) + (t.album ? " — " + esc(t.album) : "") + "</div>" +
              '<div class="np-wave mini">' + "<i></i>".repeat(5) + "</div></div>" +
            '<div class="np-lyrics" id="npLyrics"></div>' +
            '<div class="np-progress"><input class="range" type="range" min="0" max="1000" value="0" data-act="seek">' +
              '<div class="np-times"><span class="np-cur">0:00</span><span class="np-dur">' + fmtTime(t.duration) + "</span></div></div>" +
            '<div class="np-controls">' +
              '<button class="ctl' + (S.shuffle ? " on" : "") + '" data-act="toggle-shuffle">' + I.shuffle + "</button>" +
              '<button class="ctl" data-act="prev">' + I.prev + "</button>" +
              '<button class="ctl play" data-act="toggle-play">' + (S.playing ? I.pause : I.play) + "</button>" +
              '<button class="ctl" data-act="next">' + I.next + "</button>" +
              '<button class="ctl' + (S.repeat !== "off" ? " on" : "") + '" data-act="toggle-repeat">' +
                (S.repeat === "one" ? I.repeatOne : I.repeat) + "</button>" +
            "</div>" +
            '<div class="np-extra"><button class="ctl" data-act="star" data-id="' + t.id + '">' +
              '<span style="color:' + (t.starred ? "#ff6b9d" : "inherit") + '">' + I.heart + "</span></button>" +
              '<div class="vol">' + I.volume +
                '<input class="range" type="range" min="0" max="100" value="' + Math.round(S.volume * 100) + '" data-act="volume">' +
              "</div>" +
              '<button class="ctl" data-act="track-menu" data-id="' + t.id + '">' + I.more + "</button>" +
            "</div>" +
          "</div>" +
        "</div>" +
        '<div class="np-foot">Lyra · ' + esc(S.version) + "</div>" +
      "</div>";
    fillLyrics();
    syncNowPlaying();
    loadLyrics(String(t.id));
  }

  /* ---- lyrics ---- */
  async function loadLyrics(id) {
    if (S.lyrics && S.lyrics.id === id) return;
    const cached = S.lyricsCache[id];
    if (cached) {
      S.lyrics = { id: id, lines: cached.lines, synced: cached.synced, active: -1 };
      fillLyrics();
      applyLyricSync(true);
      return;
    }
    S.lyrics = { id: id, lines: [], synced: false, active: -1, loading: true };
    fillLyrics();
    let data = { lines: [], synced: false };
    try {
      const res = await API.call("getLyricsBySongId", { id: id });
      const list = (res.lyricsList && res.lyricsList.structuredLyrics) || [];
      const first = list[0];
      if (first && first.line) {
        data = {
          lines: first.line.map(l => ({ t: typeof l.start === "number" ? l.start : null, v: l.value || "" })),
          synced: !!first.synced
        };
      }
    } catch (e) { /* no lyrics */ }
    S.lyricsCache[id] = data;
    if (S.current && String(S.current.id) === String(id)) {
      S.lyrics = { id: id, lines: data.lines, synced: data.synced, active: -1 };
      fillLyrics();
      applyLyricSync(true);
    }
  }

  function fillLyrics() {
    const box = $("#npLyrics");
    if (!box) return;
    const lines = S.lyrics.lines || [];
    if (!lines.length) {
      box.classList.add("empty");
      box.innerHTML = '<div class="np-lyr-empty">' +
        '<div class="np-wave mini">' + "<i></i>".repeat(5) + "</div>" +
        "<span>暂无歌词</span>" +
        "<em>把同名 .lrc 文件放到歌曲目录，或写入内嵌歌词后重新扫描</em>" +
        "</div>";
      return;
    }
    box.classList.remove("empty");
    box.innerHTML = lines.map((l, i) => '<p class="lyr" data-i="' + i + '">' + esc(l.v || "♪") + "</p>").join("");
    if (!S.lyrics.synced) {
      box.classList.add("plain");
      box.scrollTop = 0;
    } else {
      box.classList.remove("plain");
    }
    S.lyrics.active = -1;
  }

  function applyLyricSync(force) {
    const box = $("#npLyrics");
    if (!box || !S.lyrics.lines.length || !S.lyrics.synced) return;
    if (Date.now() - S.lyricsManualAt < 3000 && !force) return;
    const ms = (audio.currentTime || 0) * 1000;
    let idx = -1;
    for (let i = 0; i < S.lyrics.lines.length; i++) {
      const st = S.lyrics.lines[i].t;
      if (st === null) continue;
      if (st <= ms + 150) idx = i; else break;
    }
    if (idx === S.lyrics.active && !force) return;
    S.lyrics.active = idx;
    const rows = box.querySelectorAll(".lyr");
    rows.forEach((row, i) => row.classList.toggle("on", i === idx));
    const target = rows[idx >= 0 ? idx : 0];
    if (target) {
      const top = target.offsetTop - box.clientHeight / 2 + target.offsetHeight / 2;
      box.scrollTo({ top: Math.max(0, top), behavior: force ? "auto" : "smooth" });
    }
  }

  function syncNowPlaying() {
    const node = $("#nowplaying");
    if (!node || !S.expanded) return;
    const total = audio.duration || (S.current ? S.current.duration : 0) || 1;
    const pct = Math.min(100, (audio.currentTime || 0) / total * 100);
    const rng = node.querySelector('.np-progress input[type="range"]');
    if (rng && !rng.dataset.dragging) {
      rng.value = String(Math.round(pct * 10));
      rng.style.setProperty("--pct", pct + "%");
    }
    const cur = node.querySelector(".np-cur");
    if (cur) cur.textContent = fmtTime(audio.currentTime || 0);
    const dur = node.querySelector(".np-dur");
    if (dur) dur.textContent = fmtTime(total);
    const play = node.querySelector(".ctl.play");
    if (play) play.innerHTML = S.playing ? I.pause : I.play;
    applyLyricSync();
  }

  function expandPlayer(open) {
    S.expanded = open === undefined ? !S.expanded : open;
    $("#nowplaying").classList.toggle("open", S.expanded);
    $("#nowplaying").setAttribute("aria-hidden", S.expanded ? "false" : "true");
    if (S.expanded) { renderNowPlaying(); }
  }

  function updateMediaSession() {
    if (!("mediaSession" in navigator) || !S.current) return;
    const t = S.current;
    const artwork = t.albumId ? [{ src: API.url("getCoverArt", { id: t.albumId, size: 512 }), sizes: "512x512", type: "image/jpeg" }] : [];
    try {
      navigator.mediaSession.metadata = new MediaMetadata({
        title: t.title, artist: t.artist, album: t.album, artwork: artwork
      });
    } catch (e) { /* ignore */ }
    navigator.mediaSession.setActionHandler("play", () => togglePlay());
    navigator.mediaSession.setActionHandler("pause", () => togglePlay());
    navigator.mediaSession.setActionHandler("previoustrack", playPrev);
    navigator.mediaSession.setActionHandler("nexttrack", () => playNext(false));
  }

  /* ---------------- queue & sheets ---------------- */
  function openSheet(html, opts) {
    const sheet = $("#sheet");
    const scrim = $("#scrim");
    sheet.innerHTML = html;
    sheet.hidden = false;
    scrim.hidden = false;
    S.sheetOpen = true;
    if (opts && opts.onMount) opts.onMount(sheet);
  }
  function closeSheet() {
    $("#sheet").hidden = true;
    $("#scrim").hidden = true;
    S.sheetOpen = false;
  }

  function openQueue() {
    const items = S.queue.map((t, i) =>
      '<div class="qitem' + (i === S.qi ? " playing" : "") + '" data-act="queue-jump" data-idx="' + i + '">' +
        '<div class="qi-num">' + (i === S.qi ? "▶" : i + 1) + "</div>" +
        art(t.albumId, t.album || t.title) +
        '<div style="min-width:0"><div class="qt">' + esc(t.title) + '</div><div class="qs">' + esc(t.artist) + "</div></div>" +
        '<div class="qdur">' + fmtTime(t.duration) + "</div>" +
      "</div>").join("");
    openSheet(
      '<div class="sheet-head"><div><div class="sheet-title">播放队列</div>' +
        '<div class="sheet-sub">' + S.queue.length + (S.queue.length ? " 首 · " + fmtLong(S.queue.reduce((a, t) => a + t.duration, 0)) : "") + "</div></div>" +
        '<div style="display:flex;gap:2px"><button class="icon-btn" data-act="clear-queue" title="清空">' + I.trash + "</button>" +
        '<button class="icon-btn" data-act="close-sheet">' + I.x + "</button></div></div>" +
      '<div class="sheet-body">' + (items || '<div class="empty" style="padding:26px 10px">队列是空的</div>') + "</div>"
    );
  }

  function openTrackMenu(trackId, anchor) {
    const t = S.queue.find(x => x.id === String(trackId)) ||
      (S.songs || []).find(x => String(x.id) === String(trackId)) || { id: trackId };
    const items = [
      { label: t.starred ? "取消收藏" : "收藏", icon: I.heart, act: "star", id: t.id },
      { label: "添加到歌单", icon: I.plus, act: "add-to-playlist", id: t.id }
    ];
    if (S.route.name === "playlist" && anchor && anchor.dataset.idx !== undefined) {
      items.push({ sep: true });
      items.push({ label: "从歌单移除", icon: I.trash, act: "remove-from-playlist", id: t.id, idx: anchor.dataset.idx, danger: true });
    }
    items.push({ sep: true });
    items.push({ label: "查看专辑", icon: I.disc, act: "open-album", id: t.albumId });
    items.push({ label: "查看艺术家", icon: I.person, act: "open-artist", id: t.artistId });
    items.push({ label: "下载", icon: I.download, act: "download", id: t.id });
    showMenu(items, anchor, t);
  }

  function showMenu(items, anchor, track) {
    closeMenu();
    const menu = document.createElement("div");
    menu.className = "menu";
    menu.innerHTML = items.map(it => {
      if (it.sep) return '<div class="menu-sep"></div>';
      if (!it || (it.id !== undefined && (it.id === null || it.id === "" || it.id === "undefined"))) return "";
      return '<button class="menu-item' + (it.danger ? " danger" : "") + '" data-act="' + it.act + '"' +
        (it.id !== undefined ? ' data-id="' + esc(it.id) + '"' : "") +
        (it.idx !== undefined ? ' data-idx="' + esc(it.idx) + '"' : "") + ">" + (it.icon || "") + esc(it.label) + "</button>";
    }).join("");
    document.body.appendChild(menu);
    const rect = anchor.getBoundingClientRect();
    const mw = menu.offsetWidth, mh = menu.offsetHeight;
    let left = rect.right - mw;
    if (left + mw > window.innerWidth - 12) left = window.innerWidth - mw - 12;
    if (left < 12) left = 12;
    let top = rect.bottom + 6;
    if (top + mh > window.innerHeight - 12) top = Math.max(12, rect.top - mh - 6);
    menu.style.left = Math.max(12, left) + "px";
    menu.style.top = top + "px";
    S.menu = menu;
    document.addEventListener("click", closeMenuOnOutside, true);
  }

  function closeMenuOnOutside(e) {
    if (S.menu && !S.menu.contains(e.target)) {
      const isTrigger = e.target.closest && e.target.closest('[data-act="track-menu"]');
      if (!isTrigger) closeMenu();
    }
  }

  function closeMenu() {
    if (S.menu) { S.menu.remove(); S.menu = null; }
    document.removeEventListener("click", closeMenuOnOutside, true);
  }

  async function openAddToPlaylist(trackId) {
    if (!S.playlists.length) {
      const res = await API.call("getPlaylists").catch(() => null);
      S.playlists = (res && res.playlists.playlist) || [];
    }
    const rows = S.playlists.map(p =>
      '<button class="row" data-act="add-to" data-pl="' + p.id + '" data-id="' + trackId + '" style="padding:9px 10px">' +
        '<div class="row-main"><div class="row-title" style="font-size:13px">' + esc(p.name) + "</div>" +
        '<div class="row-sub">' + (p.songCount || 0) + " 首</div></div>" +
        '<div class="row-chev">' + I.plus + "</div></button>").join("");
    openSheet(
      '<div class="sheet-head"><div><div class="sheet-title">添加到歌单</div></div>' +
        '<button class="icon-btn" data-act="close-sheet">' + I.x + "</button></div>" +
      '<div class="sheet-body">' +
        (rows || '<div class="empty" style="padding:20px 10px">还没有歌单</div>') +
        '<div class="menu-sep"></div>' +
        '<div style="display:flex;gap:8px;padding:8px">' +
          '<input id="newPlInline" class="field-input" placeholder="新歌单名称" style="flex:1;height:34px;padding:0 11px;border-radius:9px;border:1px solid var(--line);background:var(--surface-2)">' +
          '<button class="btn sm" data-act="create-pl-inline" data-id="' + trackId + '">新建</button>' +
        "</div>" +
      "</div>"
    );
  }

  /* ---------------- actions ---------------- */
  async function toggleStar(id, btnEl) {
    const t = S.queue.find(x => x.id === String(id)) || (S.songs || []).find(x => String(x.id) === String(id));
    const on = t ? !t.starred : true;
    try {
      await API.call(on ? "star" : "unstar", { id: id });
      if (t) t.starred = on;
      $$('[data-act="star"][data-id="' + id + '"]').forEach(b => b.classList.toggle("on", on));
      if (S.current && String(S.current.id) === String(id)) { S.current.starred = on; }
      renderNowPlaying();
      renderPlaybar();
      toast(on ? "已收藏" : "已取消收藏");
    } catch (err) { toast(err.message); }
  }

  async function refreshSidebarPlaylists() {
    const res = await API.call("getPlaylists").catch(() => null);
    S.playlists = (res && res.playlists.playlist) || [];
    renderSidebar();
    if (S.route.name === "playlists" || S.route.name === "playlist") route();
  }

  async function createPlaylistDialog(trackId) {
    openSheet(
      '<div class="sheet-head"><div class="sheet-title">新建歌单</div>' +
        '<button class="icon-btn" data-act="close-sheet">' + I.x + "</button></div>" +
      '<div class="sheet-body" style="padding:14px 16px 18px">' +
        '<label class="field"><span>歌单名称</span><input id="plName" type="text" placeholder="例如：深夜电台" style="height:38px"></label>' +
        '<div style="display:flex;gap:8px;margin-top:14px;justify-content:flex-end">' +
          '<button class="btn" data-act="close-sheet">取消</button>' +
          '<button class="btn solid" data-act="create-pl" data-id="' + (trackId || "") + '">创建</button>' +
        "</div></div>",
      { onMount: el => { const i = $("#plName", el); if (i) setTimeout(() => i.focus(), 60); } }
    );
  }

  async function promptPassword(username) {
    openSheet(
      '<div class="sheet-head"><div><div class="sheet-title">修改密码</div>' +
        '<div class="sheet-sub">' + esc(username) + "</div></div>" +
        '<button class="icon-btn" data-act="close-sheet">' + I.x + "</button></div>" +
      '<div class="sheet-body" style="padding:14px 16px 18px">' +
        '<label class="field"><span>新密码</span><input id="newPass" type="password" placeholder="至少 4 位" style="height:38px"></label>' +
        '<div style="display:flex;gap:8px;margin-top:14px;justify-content:flex-end">' +
          '<button class="btn" data-act="close-sheet">取消</button>' +
          '<button class="btn solid" data-act="save-password" data-name="' + esc(username) + '">保存</button>' +
        "</div></div>"
    );
  }

  async function newUserDialog() {
    openSheet(
      '<div class="sheet-head"><div class="sheet-title">新增用户</div>' +
        '<button class="icon-btn" data-act="close-sheet">' + I.x + "</button></div>" +
      '<div class="sheet-body" style="padding:14px 16px 18px">' +
        '<label class="field"><span>用户名</span><input id="nuName" type="text" autocomplete="off" style="height:38px"></label>' +
        '<label class="field" style="margin-top:10px"><span>密码</span><input id="nuPass" type="password" autocomplete="new-password" style="height:38px"></label>' +
        '<label class="field" style="margin-top:10px"><span>邮箱（可选）</span><input id="nuMail" type="email" style="height:38px"></label>' +
        '<label style="display:flex;align-items:center;gap:8px;margin-top:14px;font-size:13px">' +
          '<input id="nuAdmin" type="checkbox"> 管理员权限</label>' +
        '<div style="display:flex;gap:8px;margin-top:16px;justify-content:flex-end">' +
          '<button class="btn" data-act="close-sheet">取消</button>' +
          '<button class="btn solid" data-act="create-user">创建</button>' +
        "</div></div>"
    );
  }

  async function startScan() {
    try {
      await API.call("startScan");
      toast("已开始扫描音乐库");
      pollScan();
    } catch (err) {
      toast(err.message || "扫描失败");
    }
  }

  let scanTimer = null;
  function pollScan() {
    clearInterval(scanTimer);
    scanTimer = setInterval(async () => {
      try {
        const res = await API.call("getScanStatus");
        S.scan = { scanning: res.scanStatus.scanning, count: res.scanStatus.count, lastScan: res.scanStatus.lastScan };
        renderSidebar();
        if (!res.scanStatus.scanning) {
          clearInterval(scanTimer);
          S.songs = null;
          S.albums = { newest: [], frequent: [], alphabeticalByName: [] };
          S.artists = [];
          await loadCore();
          toast("扫描完成");
          renderSidebar();
          if (["home", "songs", "albums", "recent", "artists"].includes(S.route.name)) route();
        }
      } catch (e) { clearInterval(scanTimer); }
    }, 2000);
  }

  function onSearchInput(e) {
    const q = e.target.value.trim();
    S.query = e.target.value;
    clearTimeout(S.searchTimer);
    S.searchTimer = setTimeout(() => {
      if (q) {
        if (S.route.name !== "search") {
          history.replaceState(null, "", "#/search");
          S.route = { name: "search", id: null };
          highlightTabs();
          renderSidebar();
        }
        runSearch(q);
      }
    }, 260);
  }

  async function runSearch(q) {
    S.query = q;
    if (!q) return;
    const seq = ++S.searchSeq;
    try {
      await viewSearch(q);
    } catch (e) {
      if (seq === S.searchSeq) toast(e.message);
    }
  }

  function logout(msg) {
    API.clearCreds();
    API.local.del("lyra.player");
    API.local.del("lyra.pos");
    S.user = null;
    S.queue = [];
    S.qi = -1;
    S.current = null;
    pendingSeek = 0;
    audio.pause();
    audio.removeAttribute("src");
    $("#app").hidden = true;
    $("#login").hidden = false;
    $("#loginError").textContent = msg || "";
    $("#loginPass").value = "";
    $("#loginUser").value = API.local.get("lyra.lastUser", "");
    setTimeout(() => $("#loginPass").focus(), 200);
  }

  /* ---------------- events ---------------- */
  document.addEventListener("click", async e => {
    const trigger = e.target.closest("[data-act]");
    if (!trigger) { closeMenu(); return; }
    const act = trigger.dataset.act;
    const id = trigger.dataset.id;
    const data = trigger.dataset;

    switch (act) {
      case "nav": go(data.to, data.id); break;
      case "back": history.back(); break;
      case "forward": history.forward(); break;
      case "open-album": go("album", id); break;
      case "open-artist": if (id) go("artist", id); break;
      case "open-playlist": go("playlist", id); break;
      case "open-genre": go("genre", encodeURIComponent(data.name)); break;
      case "album-sort": S.albumSort = data.sort; API.local.set("lyra.albumSort", data.sort); viewAlbums(data.sort); break;
      case "play-album": {
        e.stopPropagation();
        const res = await API.call("getAlbum", { id: id });
        playTracks(res.album.song || [], 0);
        break;
      }
      case "play-list": {
        const list = S.lists[data.list] || [];
        playTracks(list, Number(data.idx) || 0);
        break;
      }
      case "shuffle-list": {
        const list = (S.lists[data.list] || []).slice();
        for (let i = list.length - 1; i > 0; i--) {
          const j = Math.floor(Math.random() * (i + 1));
          [list[i], list[j]] = [list[j], list[i]];
        }
        S.shuffle = false;
        playTracks(list, 0);
        break;
      }
      case "play-track": {
        const list = S.lists[data.list] || [];
        playTracks(list, Number(data.idx) || 0);
        break;
      }
      case "play-random": playRandom(); break;
      case "play-artist": {
        const res = await API.call("getArtist", { id: id });
        const albums = res.artist.album || [];
        const all = [];
        for (const al of albums) {
          const r = await API.call("getAlbum", { id: al.id });
          (r.album.song || []).forEach(s => all.push(s));
        }
        if (!all.length) { toast("该艺术家还没有歌曲"); break; }
        playTracks(all, 0);
        break;
      }
      case "toggle-play": togglePlay(); break;
      case "prev": playPrev(); break;
      case "next": playNext(false); break;
      case "expand": expandPlayer(true); break;
      case "collapse": expandPlayer(false); break;
      case "toggle-shuffle": S.shuffle = !S.shuffle; renderPlaybar(); renderNowPlaying(); toast(S.shuffle ? "随机播放已开启" : "随机播放已关闭"); break;
      case "toggle-repeat":
        S.repeat = S.repeat === "off" ? "all" : S.repeat === "all" ? "one" : "off";
        renderPlaybar(); renderNowPlaying();
        toast(S.repeat === "off" ? "循环已关闭" : S.repeat === "all" ? "列表循环" : "单曲循环");
        break;
      case "star": toggleStar(id, trigger); break;
      case "track-menu": {
        e.stopPropagation();
        const track = (S.songs || []).find(x => String(x.id) === String(id)) ||
          S.queue.find(x => x.id === String(id)) || { id: id };
        openTrackMenu(id, trigger);
        break;
      }
      case "album-menu": {
        showMenu([
          { label: "播放专辑", icon: I.play, act: "play-album", id: id },
          { label: "添加到队列", icon: I.queue, act: "queue-album", id: id }
        ], trigger);
        break;
      }
      case "queue-album": {
        const res = await API.call("getAlbum", { id: id });
        (res.album.song || []).forEach(s => S.queue.push(normalizeQueue([s])[0]));
        saveQueue();
        toast("已加入队列");
        break;
      }
      case "playlist-menu": {
        showMenu([
          { label: "重命名", icon: I.edit, act: "rename-playlist", id: id },
          { label: "删除歌单", icon: I.trash, act: "delete-playlist", id: id, danger: true }
        ], trigger);
        break;
      }
      case "add-to-playlist": openAddToPlaylist(id); break;
      case "remove-from-playlist": {
        const idx = parseInt(trigger.dataset.idx || "-1", 10);
        if (!S.playlistId || idx < 0) break;
        try {
          await API.call("updatePlaylist", { playlistId: S.playlistId, songIndexToRemove: idx });
          toast("已从歌单移除");
          route();
        } catch (err) { toast(err.message); }
        break;
      }
      case "add-to": {
        await API.call("updatePlaylist", { playlistId: data.pl, songIdToAdd: id });
        toast("已添加到歌单");
        closeSheet();
        refreshSidebarPlaylists();
        break;
      }
      case "create-pl-inline": {
        const name = ($("#newPlInline") || {}).value || "新建歌单";
        const res = await API.call("createPlaylist", { name: name.trim() || "新建歌单", songId: id });
        toast("已创建并添加");
        closeSheet();
        refreshSidebarPlaylists();
        if (res.playlist && S.route.name === "playlist") route();
        break;
      }
      case "create-pl": {
        const name = (($("#plName") || {}).value || "").trim();
        if (!name) { toast("请输入歌单名称"); break; }
        const res = await API.call("createPlaylist", { name: name, songId: data.id || "" });
        closeSheet();
        await refreshSidebarPlaylists();
        toast("歌单已创建");
        if (res.playlist) go("playlist", res.playlist.id);
        break;
      }
      case "new-playlist": createPlaylistDialog(); break;
      case "rename-playlist": {
        const p = S.playlists.find(x => String(x.id) === String(id));
        openSheet(
          '<div class="sheet-head"><div class="sheet-title">重命名歌单</div>' +
            '<button class="icon-btn" data-act="close-sheet">' + I.x + "</button></div>" +
          '<div class="sheet-body" style="padding:14px 16px 18px">' +
            '<label class="field"><span>名称</span><input id="renName" type="text" value="' + esc(p ? p.name : "") + '" style="height:38px"></label>' +
            '<div style="display:flex;gap:8px;margin-top:14px;justify-content:flex-end">' +
              '<button class="btn" data-act="close-sheet">取消</button>' +
              '<button class="btn solid" data-act="save-rename" data-id="' + id + '">保存</button></div></div>'
        );
        break;
      }
      case "save-rename": {
        const name = (($("#renName") || {}).value || "").trim();
        if (!name) { toast("名称不能为空"); break; }
        await API.call("updatePlaylist", { playlistId: id, name: name });
        closeSheet();
        await refreshSidebarPlaylists();
        toast("已重命名");
        break;
      }
      case "delete-playlist": {
        if (!confirm("确定删除这个歌单吗？")) break;
        await API.call("deletePlaylist", { id: id });
        await refreshSidebarPlaylists();
        toast("歌单已删除");
        if (S.route.name === "playlist") go("playlists");
        break;
      }
      case "download": {
        const a = document.createElement("a");
        a.href = API.url("download", { id: id });
        a.download = "";
        document.body.appendChild(a);
        a.click();
        a.remove();
        break;
      }
      case "toggle-lyrics": {
        S.showLyrics = !S.showLyrics;
        API.local.set("lyra.showLyrics", S.showLyrics);
        const np = $("#nowplaying");
        np.classList.toggle("lyrics-mode", S.showLyrics);
        np.classList.toggle("lyrics-off", !S.showLyrics);
        $$('[data-act="toggle-lyrics"]').forEach(b => b.classList.toggle("active", S.showLyrics));
        if (S.showLyrics) { fillLyrics(); applyLyricSync(true); }
        break;
      }
      case "toggle-queue": {
        if (S.sheetOpen) closeSheet(); else openQueue();
        break;
      }
      case "close-sheet": closeSheet(); break;
      case "clear-queue": {
        S.queue = S.current ? [S.current] : [];
        S.qi = S.current ? 0 : -1;
        saveQueue();
        savePos();
        openQueue();
        break;
      }
      case "queue-jump": {
        S.qi = Number(data.idx);
        playCurrent();
        closeSheet();
        break;
      }
      case "toggle-theme": {
        S.theme = S.theme === "auto" ? "light" : S.theme === "light" ? "dark" : "auto";
        API.local.set("lyra.theme", S.theme);
        applyTheme();
        renderTopbar();
        break;
      }
      case "scan-now": startScan(); break;
      case "songs-more": {
        S.songsShown = Math.min((S.songs || []).length, (S.songsShown || 400) + 400);
        viewSongs();
        break;
      }
      case "copy-origin":
        try { await navigator.clipboard.writeText(location.origin); toast("已复制服务器地址"); }
        catch (e2) { toast(location.origin); }
        break;
      case "logout": logout(""); break;
      case "change-password": promptPassword(S.user ? S.user.username : ""); break;
      case "save-password": {
        const pass = (($("#newPass") || {}).value || "").trim();
        if (pass.length < 4) { toast("密码至少 4 位"); break; }
        try {
          await API.call("changePassword", { username: data.name, password: pass });
          closeSheet();
          toast("密码已更新");
        } catch (err) { toast(err.message); }
        break;
      }
      case "new-user": newUserDialog(); break;
      case "create-user": {
        const name = (($("#nuName") || {}).value || "").trim();
        const pass = (($("#nuPass") || {}).value || "").trim();
        const mail = (($("#nuMail") || {}).value || "").trim();
        const admin = ($("#nuAdmin") || {}).checked;
        if (!name || !pass) { toast("用户名和密码不能为空"); break; }
        try {
          await API.call("createUser", { username: name, password: pass, email: mail, adminRole: admin ? "true" : "false" });
          closeSheet();
          toast("用户已创建");
          route();
        } catch (err) { toast(err.message); }
        break;
      }
      case "reset-user": promptPassword(data.name); break;
      case "delete-user": {
        if (!confirm("确定删除用户 " + data.name + " 吗？")) break;
        try {
          await API.call("deleteUser", { username: data.name });
          toast("用户已删除");
          route();
        } catch (err) { toast(err.message); }
        break;
      }
      default: break;
    }
    if (act !== "track-menu" && act !== "album-menu" && act !== "playlist-menu") closeMenu();
  });

  document.addEventListener("change", e => {
    const sel = e.target.closest("[data-set]");
    if (!sel) return;
    const key = sel.dataset.set;
    if (key === "quality") {
      S.quality = sel.value;
      API.local.set("lyra.quality", sel.value);
      if (S.current) { const t = S.current; audio.src = streamURL(t); audio.play().catch(() => {}); }
      toast("音质设置已更新");
    } else if (key === "theme") {
      S.theme = sel.value;
      API.local.set("lyra.theme", sel.value);
      applyTheme();
      renderTopbar();
    }
  });

  // seek / volume inputs
  document.addEventListener("input", e => {
    const rng = e.target.closest('input[type="range"]');
    if (!rng) return;
    const pct = ((Number(rng.value) - Number(rng.min)) / (Number(rng.max) - Number(rng.min))) * 100;
    rng.style.setProperty("--pct", pct + "%");
    if (rng.dataset.act === "seek") {
      rng.dataset.dragging = "1";
      const total = audio.duration || (S.current ? S.current.duration : 0) || 0;
      const target = (Number(rng.value) / 1000) * total;
      const cur = rng.parentElement.querySelector(".time.cur, .np-cur");
      if (cur) cur.textContent = fmtTime(target);
    } else if (rng.dataset.act === "volume") {
      S.volume = Number(rng.value) / 100;
      audio.volume = S.volume;
      API.local.set("lyra.volume", S.volume);
    }
  });

  document.addEventListener("change", e => {
    const rng = e.target.closest('input[type="range"]');
    if (!rng || rng.dataset.act !== "seek") return;
    const total = audio.duration || (S.current ? S.current.duration : 0) || 0;
    if (total) audio.currentTime = (Number(rng.value) / 1000) * total;
    delete rng.dataset.dragging;
  });

  document.addEventListener("keydown", e => {
    const tag = (e.target.tagName || "").toLowerCase();
    if (tag === "input" || tag === "textarea" || tag === "select" || e.metaKey || e.ctrlKey) return;
    if (e.code === "Space") { e.preventDefault(); togglePlay(); }
    else if (e.code === "ArrowRight" && S.current) audio.currentTime = Math.min(audio.duration || 0, audio.currentTime + 5);
    else if (e.code === "ArrowLeft" && S.current) audio.currentTime = Math.max(0, audio.currentTime - 5);
    else if (e.code === "Escape") { if (S.expanded) expandPlayer(false); else closeSheet(); closeMenu(); }
    else if (e.key === "/") { e.preventDefault(); $("#searchInput").focus(); }
  });

  let lastPosSave = 0;
  // audio lifecycle
  audio.addEventListener("play", () => {
    S.playing = true;
    document.body.classList.add("audio-playing");
    $("#nowplaying").classList.add("is-playing");
    syncPlaybar(); syncNowPlaying();
    if (navigator.mediaSession) navigator.mediaSession.playbackState = "playing";
  });
  audio.addEventListener("pause", () => {
    S.playing = false;
    document.body.classList.remove("audio-playing");
    $("#nowplaying").classList.remove("is-playing");
    syncPlaybar(); syncNowPlaying();
    savePos();
    if (navigator.mediaSession) navigator.mediaSession.playbackState = "paused";
  });
  audio.addEventListener("timeupdate", () => {
    syncPlaybar();
    if (Date.now() - lastPosSave > 5000) { lastPosSave = Date.now(); savePos(); }
    if (!S.scrobbled && audio.currentTime > 20 && S.current) {
      S.scrobbled = true;
      API.call("scrobble", { id: S.current.id, submission: "true" }).catch(() => {});
    }
  });
  audio.addEventListener("ended", () => playNext(true));
  audio.addEventListener("error", () => {
    if (!S.current || !audio.src || restoreQuiet) return;
    toast("音频加载失败，试试在设置中切换音质");
  });
  audio.addEventListener("loadedmetadata", () => {
    if (pendingSeek > 0) {
      const dur = isFinite(audio.duration) ? audio.duration : 0;
      const target = dur > 0 ? Math.min(pendingSeek, Math.max(0, dur - 0.5)) : pendingSeek;
      try { audio.currentTime = target; } catch (e) { /* ignore */ }
      pendingSeek = 0;
    }
    syncPlaybar();
  });

  window.addEventListener("pagehide", () => savePos());
  document.addEventListener("visibilitychange", () => {
    if (document.visibilityState === "hidden") savePos();
  });

  $("#content").addEventListener("scroll", () => {
    $("#topbar").classList.toggle("scrolled", $("#content").scrollTop > 20);
  }, { passive: true });

  document.addEventListener("wheel", e => {
    if (e.target.closest(".np-lyrics")) S.lyricsManualAt = Date.now();
  }, { passive: true });
  document.addEventListener("touchmove", e => {
    if (e.target.closest(".np-lyrics")) S.lyricsManualAt = Date.now();
  }, { passive: true });

  $("#scrim").addEventListener("click", closeSheet);
  $("#nowplaying").addEventListener("click", e => {
    if (e.target.id === "nowplaying") expandPlayer(false);
  });

  window.addEventListener("hashchange", () => {
    const r = parseHash();
    if (r.name === "search") return;
    route();
  });

  /* ---------------- auth / boot ---------------- */
  let setupMode = false;

  function applyLoginMode(setup) {
    setupMode = !!setup;
    $("#loginSub").textContent = setup ? "首次使用，创建管理员账号" : "你的私人音乐流媒体";
    $("#loginPass2Field").hidden = !setup;
    $("#loginBtn").textContent = setup ? "创建账号" : "登录";
    $("#loginFoot").textContent = setup
      ? "该账号拥有管理员权限，之后可在设置里添加其他用户"
      : "支持 Subsonic 协议客户端接入";
    $("#loginUser").placeholder = setup ? "2 到 32 个字符" : "admin";
    $("#loginPass").placeholder = setup ? "至少 6 个字符" : "••••••••";
    $("#loginPass").setAttribute("autocomplete", setup ? "new-password" : "current-password");
    $("#loginError").textContent = "";
  }

  function showLogin(setup) {
    $("#boot").classList.add("hide");
    $("#login").hidden = false;
    const last = API.local.get("lyra.lastUser", "");
    $("#loginUser").value = setup ? "" : last;
    applyLoginMode(setup);
    if (setup) $("#loginUser").focus();
  }

  async function setupRequired() {
    try {
      const res = await fetch("/api/setup", { headers: { Accept: "application/json" } });
      if (!res.ok) return false;
      const data = await res.json();
      return !!data.needed;
    } catch (e) { return false; }
  }

  $("#loginForm").addEventListener("submit", async e => {
    e.preventDefault();
    const user = $("#loginUser").value.trim();
    const pass = $("#loginPass").value;
    const btn = $("#loginBtn");
    const err = $("#loginError");
    const idle = setupMode ? "创建账号" : "登录";
    if (!user || !pass) { err.textContent = "请输入用户名和密码"; return; }
    if (setupMode) {
      if (user.length < 2) { err.textContent = "用户名至少 2 个字符"; return; }
      if (pass.length < 6) { err.textContent = "密码至少 6 个字符"; return; }
      if (pass !== $("#loginPass2").value) { err.textContent = "两次输入的密码不一致"; return; }
    }
    btn.disabled = true;
    btn.textContent = setupMode ? "正在创建…" : "正在登录…";
    err.textContent = "";
    try {
      if (setupMode) {
        const res = await fetch("/api/setup", {
          method: "POST",
          headers: { "Content-Type": "application/json" },
          body: JSON.stringify({ username: user, password: pass })
        });
        if (!res.ok) {
          const data = await res.json().catch(() => ({}));
          throw new Error(data.error || "创建账号失败");
        }
      }
      await API.login(user, pass);
      API.local.set("lyra.lastUser", user);
      await enterApp();
    } catch (ex) {
      err.textContent = ex.message || "登录失败";
      $(".login-card").classList.add("shake");
      setTimeout(() => $(".login-card").classList.remove("shake"), 450);
    } finally {
      btn.disabled = false;
      btn.textContent = idle;
    }
  });

  async function enterApp() {
    $("#login").hidden = true;
    $("#app").hidden = false;
    $("#boot").classList.add("hide");
    try {
      await loadCore();
      restorePlayer();
      renderSidebar();
      renderTopbar();
      renderTabbar();
      renderPlaybar();
      await route();
      pollScanOnce();
    } catch (e) {
      toast("加载失败：" + e.message);
    }
  }

  async function pollScanOnce() {
    try {
      const res = await API.call("getScanStatus");
      S.scan = { scanning: res.scanStatus.scanning, count: res.scanStatus.count, lastScan: res.scanStatus.lastScan };
      renderSidebar();
      if (res.scanStatus.scanning) pollScan();
    } catch (e) { /* ignore */ }
  }

  async function boot() {
    applyTheme();
    $("#bootLogo").innerHTML = "";
    $("#loginLogo").innerHTML = "";
    const needed = await setupRequired();
    if (needed) API.clearCreds();
    if (needed || !API.creds) {
      showLogin(needed);
      return;
    }
    try {
      await API.ping();
      await enterApp();
    } catch (e) {
      API.clearCreds();
      showLogin(false);
      $("#loginError").textContent = e.code === 40 ? "登录已过期，请重新登录" : "";
    }
  }

  boot();
})();
