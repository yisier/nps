/* Lightweight zero-dependency i18n for the NPS admin UI.
 * Translates static DOM text/placeholder/aria-label and exposes:
 *   _('中文源文本')  -> translated string (source fallback)
 *   tr('backend message') -> translated backend reply (XML key/value lookup)
 *   i18nReady(fn)   -> run fn after the language pack is loaded
 *   setLang(code)   -> persist language cookie and reload
 *   i18nColon()     -> locale-appropriate colon
 */
(function () {
  var BASE = window.NPS_BASE || '';
  var dict = {}, menu = {}, langs = [];
  var defaultLang = 'zh-CN', currentLang = 'zh-CN';
  var textMap = {}, replyMap = {}, i18nReadyFlag = false, i18nQueue = [];

  function normSpace(s) { return String(s == null ? '' : s).replace(/\s+/g, ' ').trim(); }
  function normReply(s) { return String(s == null ? '' : s).replace(/[\s,.?]/g, '').toLowerCase(); }
  function getCookie(name) {
    var cs = document.cookie ? document.cookie.split(';') : [];
    for (var i = 0; i < cs.length; i++) {
      var p = cs[i].replace(/^\s+/, ''), idx = p.indexOf('=');
      if (idx > 0 && decodeURIComponent(p.slice(0, idx)) === name) {
        try { return decodeURIComponent(p.slice(idx + 1)); } catch (e) { return p.slice(idx + 1); }
      }
    }
    return '';
  }
  function setCookie(name, val, days) {
    var d = new Date();
    d.setTime(d.getTime() + days * 86400000);
    var base = BASE.replace(/\/+$/, '');
    document.cookie = name + '=' + encodeURIComponent(val) + '; expires=' + d.toUTCString() + '; path=' + (base || '') + '/; SameSite=Lax';
  }
  function normLang(lang) {
    if (!lang) return null;
    var lower = String(lang).toLowerCase(), primary = lower.split('-')[0], fallback = null;
    for (var i = 0; i < langs.length; i++) {
      var k = langs[i], lk = k.toLowerCase();
      if (lk === lower) return k;
      if (fallback == null && lk.split('-')[0] === primary) fallback = k;
    }
    return fallback;
  }
  function desiredLang() {
    var cand = [getCookie('lang')];
    if (navigator.languages && navigator.languages.length) {
      for (var i = 0; i < navigator.languages.length; i++) cand.push(navigator.languages[i]);
    } else if (navigator.language) {
      cand.push(navigator.language);
    }
    for (var j = 0; j < cand.length; j++) {
      var m = normLang(cand[j]);
      if (m) return m;
    }
    return defaultLang;
  }
  function buildMaps() {
    textMap = {}; replyMap = {};
    for (var key in dict) {
      var e = dict[key], zh = e['zh-CN'];
      if (zh) {
        var target = currentLang === 'zh-CN' ? zh : (e[currentLang] !== undefined ? e[currentLang] : (e[defaultLang] !== undefined ? e[defaultLang] : zh));
        textMap[normSpace(zh)] = target;
      }
      replyMap[normReply(key)] = key;
      for (var l in e) {
        if (e[l]) {
          var rn = normReply(e[l]);
          if (rn && replyMap[rn] === undefined) replyMap[rn] = key;
        }
      }
    }
  }
  function translateText(s) {
    if (currentLang === 'zh-CN') return null;
    var v = textMap[normSpace(s)];
    return v === undefined ? null : v;
  }
  window._ = function (src) {
    if (currentLang === 'zh-CN') return src;
    var v = textMap[normSpace(src)];
    return v === undefined ? src : v;
  };
  window.tr = function (msg) {
    if (!msg) return msg;
    var key = replyMap[normReply(msg)];
    if (!key || !dict[key]) return msg;
    var e = dict[key];
    return e[currentLang] !== undefined ? e[currentLang] : (e[defaultLang] !== undefined ? e[defaultLang] : msg);
  };
  function applyAttr(el, attr) {
    if (!el || !el.getAttribute) return;
    var v = el.getAttribute(attr);
    if (!v) return;
    var tr = translateText(v);
    if (tr !== null) el.setAttribute(attr, tr);
  }
  function applyDom(root) {
    if (!root || currentLang === 'zh-CN') return;
    if (root.nodeType === 1) {
      applyAttr(root, 'placeholder'); applyAttr(root, 'title'); applyAttr(root, 'aria-label');
    }
    if (root.querySelectorAll) {
      var els = root.querySelectorAll('[placeholder],[title],[aria-label]');
      for (var i = 0; i < els.length; i++) {
        applyAttr(els[i], 'placeholder'); applyAttr(els[i], 'title'); applyAttr(els[i], 'aria-label');
      }
    }
    var walker = document.createTreeWalker(root, NodeFilter.SHOW_TEXT, {
      acceptNode: function (node) {
        var p = node.parentNode;
        if (!p) return NodeFilter.FILTER_REJECT;
        var tag = p.nodeName;
        if (tag === 'SCRIPT' || tag === 'STYLE' || tag === 'NOSCRIPT' || tag === 'TEXTAREA') return NodeFilter.FILTER_REJECT;
        return NodeFilter.FILTER_ACCEPT;
      }
    });
    var n, changes = [];
    while ((n = walker.nextNode())) {
      var raw = n.nodeValue;
      if (!raw) continue;
      var m = raw.match(/^(\s*)([\s\S]*?)(\s*)$/);
      if (!m || !m[2]) continue;
      var tr = translateText(m[2]);
      if (tr !== null) changes.push([n, m[1], tr, m[3]]);
    }
    for (var c = 0; c < changes.length; c++) {
      var x = changes[c];
      x[0].nodeValue = x[1] + x[2] + x[3];
    }
  }
  function populateLangSel() {
    var sel = document.getElementById('langsel');
    if (!sel) return;
    if (sel.options.length === 0) {
      for (var i = 0; i < langs.length; i++) {
        var o = document.createElement('option');
        o.value = langs[i];
        o.textContent = menu[langs[i]] || langs[i];
        sel.appendChild(o);
      }
    }
    sel.value = currentLang;
    sel.style.display = langs.length > 1 ? '' : 'none';
  }
  function applyAll() {
    document.documentElement.lang = currentLang;
    populateLangSel();
    if (currentLang === 'zh-CN') return;
    var titleEl = document.querySelector('title');
    if (titleEl) applyDom(titleEl);
    if (document.body) applyDom(document.body);
  }
  function runQueue() {
    var q = i18nQueue; i18nQueue = [];
    for (var i = 0; i < q.length; i++) {
      try { q[i](); } catch (e) { if (window.console) console.error(e); }
    }
  }
  window.i18nReady = function (fn) { if (i18nReadyFlag) fn(); else i18nQueue.push(fn); };
  window.setLang = function (lang) { setCookie('lang', lang, 36500); location.reload(); };
  window.i18nColon = function () { return /^zh/i.test(currentLang) ? '：' : ': '; };
  function finishI18n() {
    i18nReadyFlag = true;
    buildMaps();
    applyAll();
    runQueue();
  }
  function loadI18n() {
    if (!window.fetch || !window.DOMParser) { finishI18n(); return; }
    var url = BASE + '/static/page/languages.xml?v=' + encodeURIComponent(window.NPS_VERSION || '');
    fetch(url, { credentials: 'same-origin' }).then(function (r) {
      if (!r.ok) throw new Error('HTTP ' + r.status);
      return r.text();
    }).then(function (xml) {
      try {
        var p = new DOMParser().parseFromString(xml, 'application/xml');
        if (!p || p.getElementsByTagName('parsererror').length) throw new Error('parse error');
        var root = p.documentElement;
        var defEl = root.getElementsByTagName('default')[0];
        if (defEl && defEl.textContent.trim()) defaultLang = defEl.textContent.trim();
        var langsEl = root.getElementsByTagName('languages')[0];
        if (langsEl) {
          for (var i = 0; i < langsEl.children.length; i++) {
            var c = langsEl.children[i], code = c.nodeName, label = (c.textContent || '').trim();
            langs.push(code);
            menu[code] = label || code;
          }
        }
        var nodes = root.getElementsByTagName('lang');
        for (var j = 0; j < nodes.length; j++) {
          var id = nodes[j].getAttribute('id');
          if (!id) continue;
          var e = {}, ch = nodes[j].children;
          for (var k = 0; k < ch.length; k++) {
            e[ch[k].nodeName] = (ch[k].textContent || '').trim();
          }
          dict[id] = e;
        }
        if (!defaultLang) defaultLang = langs[0] || 'zh-CN';
        currentLang = desiredLang();
      } catch (err) {
        if (window.console) console.warn('i18n:', err);
        defaultLang = defaultLang || 'zh-CN';
        currentLang = defaultLang;
      }
      finishI18n();
    }).catch(function (err) {
      if (window.console) console.warn('i18n:', err);
      finishI18n();
    });
  }
  loadI18n();
  document.addEventListener('DOMContentLoaded', function () {
    if (i18nReadyFlag) applyAll();
  });
})();
