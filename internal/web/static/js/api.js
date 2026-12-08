/* Subsonic client used by the Lyra interface */
const API = (function () {
  const LS = {
    get(key, def) {
      try {
        const raw = localStorage.getItem(key);
        return raw ? JSON.parse(raw) : def;
      } catch (e) { return def; }
    },
    set(key, val) {
      try { localStorage.setItem(key, JSON.stringify(val)); } catch (e) { /* ignore */ }
    },
    del(key) { try { localStorage.removeItem(key); } catch (e) { /* ignore */ } }
  };

  function randSalt(len) {
    const bytes = new Uint8Array(len || 12);
    (window.crypto || window.msCrypto).getRandomValues(bytes);
    return Array.from(bytes, b => ("0" + b.toString(16)).slice(-2)).join("");
  }

  const api = {
    creds: LS.get("lyra.creds", null),
    version: "1.16.1",
    client: "Lyra",
    lastError: null,

    saveCreds(creds) { this.creds = creds; LS.set("lyra.creds", creds); },
    clearCreds() { this.creds = null; LS.del("lyra.creds"); },

    params(extra) {
      const p = Object.assign({
        u: this.creds ? this.creds.u : "",
        t: this.creds ? this.creds.t : "",
        s: this.creds ? this.creds.s : "",
        v: this.version,
        c: this.client,
        f: "json"
      }, extra || {});
      return p;
    },

    url(method, extra) {
      const p = this.params(extra);
      const qs = new URLSearchParams();
      Object.keys(p).forEach(k => {
        const v = p[k];
        if (v === undefined || v === null) return;
        if (Array.isArray(v)) { v.forEach(item => qs.append(k, item)); return; }
        qs.append(k, String(v));
      });
      return "/rest/" + method + "?" + qs.toString();
    },

    async call(method, extra) {
      const res = await fetch(this.url(method, extra), { headers: { Accept: "application/json" } });
      if (!res.ok && res.status !== 200) {
        const err = new Error("服务不可用 (" + res.status + ")");
        err.code = res.status;
        throw err;
      }
      const data = await res.json().catch(() => null);
      const body = data && data["subsonic-response"];
      if (!body) throw new Error("返回数据异常");
      if (body.status !== "ok") {
        const e = new Error((body.error && body.error.message) || "请求失败");
        e.code = body.error ? body.error.code : -1;
        throw e;
      }
      return body;
    },

    async ping(creds) {
      const prev = this.creds;
      if (creds) this.creds = creds;
      try {
        await this.call("ping");
        return true;
      } finally {
        if (creds && !prev) this.creds = prev;
      }
    },

    async login(username, password) {
      const salt = randSalt(12);
      const token = md5(password + salt);
      const creds = { u: username, t: token, s: salt };
      await this.ping(creds);
      this.saveCreds(creds);
      return creds;
    },

    async stats() { return fetch("/api/stats?" + new URLSearchParams(this.params()).toString()).then(r => r.json()); },
    async versionInfo() { return fetch("/api/version").then(r => r.json()); },

    local: LS
  };

  return api;
})();
