// app.js - 全局工具：token 管理、API 封装、导航栏注入。单一职责：前端基础设施。
(function () {
  'use strict';

  const TOKEN_KEY = 'skill_token';
  const USER_KEY = 'skill_user';

  /** Token 存取 */
  const Token = {
    get: () => localStorage.getItem(TOKEN_KEY),
    set: (t) => localStorage.setItem(TOKEN_KEY, t),
    clear: () => { localStorage.removeItem(TOKEN_KEY); localStorage.removeItem(USER_KEY); },
  };

  /** 用户信息存取 */
  const User = {
    get: () => {
      const raw = localStorage.getItem(USER_KEY);
      try { return raw ? JSON.parse(raw) : null; } catch { return null; }
    },
    set: (u) => localStorage.setItem(USER_KEY, JSON.stringify(u || {})),
  };

  /**
   * API 封装：统一附加 token、解析统一响应结构、处理 401 跳登录。
   * 单一职责：与后端 API 协议对齐。
   */
  async function request(method, url, body) {
    const opts = { method, headers: {} };
    const token = Token.get();
    if (token) opts.headers['Authorization'] = 'Bearer ' + token;
    if (body !== undefined && body !== null) {
      if (body instanceof FormData) {
        opts.body = body; // FormData 自带 Content-Type
      } else {
        opts.headers['Content-Type'] = 'application/json';
        opts.body = JSON.stringify(body);
      }
    }
    let resp;
    try {
      resp = await fetch(url, opts);
    } catch (e) {
      throw new Error('网络错误：' + e.message);
    }
    // 401：token 失效，清理并跳登录
    if (resp.status === 401) {
      Token.clear();
      if (!location.pathname.startsWith('/login') && !location.pathname.startsWith('/register')) {
        location.href = '/login';
      }
      const err = await safeJson(resp);
      throw new Error((err && err.message) || '未登录或登录已过期');
    }
    const data = await safeJson(resp);
    if (!resp.ok || (data && data.code !== 0)) {
      throw new Error((data && data.message) || ('请求失败 (' + resp.status + ')'));
    }
    return data ? data.data : null;
  }

  async function safeJson(resp) {
    try { return await resp.json(); } catch { return null; }
  }

  const API = {
    get: (u) => request('GET', u),
    post: (u, b) => request('POST', u, b),
    put: (u, b) => request('PUT', u, b),
    del: (u) => request('DELETE', u),
  };

  /** 渲染导航栏用户区域。已登录显示用户名+退出，未登录显示登录/注册按钮。 */
  function renderNav() {
    const el = document.getElementById('nav-user');
    if (!el) return;
    const user = User.get();
    const token = Token.get();
    if (user && token) {
      el.innerHTML = `
        <a href="/goals" class="hover:text-brand-600">目标</a>
        <span class="text-slate-300">|</span>
        <span class="text-slate-600">${escapeHtml(user.name || user.email || '用户')}</span>
        <button id="logout-btn" class="text-slate-500 hover:text-red-500">退出</button>`;
      const btn = document.getElementById('logout-btn');
      if (btn) btn.onclick = () => { Token.clear(); location.href = '/login'; };
    } else {
      el.innerHTML = `
        <a href="/login" class="text-brand-600">登录</a>
        <a href="/register" class="border px-3 py-1 rounded hover:bg-slate-100">注册</a>`;
    }
  }

  function escapeHtml(s) {
    return String(s || '').replace(/[&<>"']/g, ch => ({
      '&':'&amp;','<':'&lt;','>':'&gt;','"':'&quot;',"'":'&#39;'
    }[ch]));
  }

  /** 需要登录的页面：无 token 直接跳登录。 */
  function requireAuth() {
    if (!Token.get()) {
      location.href = '/login';
      return false;
    }
    return true;
  }

  /** 简易 toast 提示。 */
  function toast(msg, type) {
    const t = document.createElement('div');
    t.className = 'fixed top-4 right-4 px-4 py-2 rounded shadow-lg text-white z-50 ' +
      (type === 'error' ? 'bg-red-500' : 'bg-emerald-500');
    t.textContent = msg;
    document.body.appendChild(t);
    setTimeout(() => t.remove(), 2500);
  }

  // 暴露到全局
  window.App = { Token, User, API, renderNav, requireAuth, escapeHtml, toast };

  // DOM 就绪后渲染导航
  document.addEventListener('DOMContentLoaded', renderNav);
})();
