// auth.js - 登录/注册逻辑。单一职责：认证表单处理与 token 存储。
window.Auth = (function () {
  function formToObj(fd) {
    const o = {};
    fd.forEach((v, k) => o[k] = v);
    return o;
  }

  async function onAuthSuccess(resp) {
    App.Token.set(resp.token);
    App.User.set({ user_id: resp.user_id, email: resp.email, name: resp.name });
    App.toast('登录成功');
    setTimeout(() => location.href = '/', 600);
  }

  async function login(fd) {
    try {
      const resp = await App.API.post('/api/v1/auth/login', formToObj(fd));
      await onAuthSuccess(resp);
    } catch (e) {
      showError(e.message);
    }
  }

  async function register(fd) {
    try {
      const resp = await App.API.post('/api/v1/auth/register', formToObj(fd));
      await onAuthSuccess(resp);
    } catch (e) {
      showError(e.message);
    }
  }

  function showError(msg) {
    const el = document.getElementById('form-error');
    if (el) { el.textContent = msg; el.classList.remove('hidden'); }
    App.toast(msg, 'error');
  }

  return { login, register };
})();
