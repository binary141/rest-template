import { computed, ref } from 'vue';
import { defineStore } from 'pinia';
import api, { setGlobalRequestHeader } from '@/utils/api';
import { clearActivity, touchActivity } from '@/utils/session';

export const useUsersStore = defineStore('users', () => {
  // Only the session token is persisted. The user is loaded from GET /me.
  // An older build stored the user in localStorage too, so remove that copy.
  localStorage.removeItem('user');

  const storedToken = localStorage.getItem('token');
  const token = ref(storedToken);
  const loggedIn = ref(storedToken !== null);
  const user = ref(null);
  const roles = ref([]);

  // Admin status comes from the admin role, the same check the API uses.
  const isAdmin = computed(() => roles.value.some((role) => role.name === 'admin'));

  // Restore auth header on page load
  if (storedToken) {
    setGlobalRequestHeader('Authorization', `Token ${storedToken}`);
  }

  function setToken(value) {
    token.value = value;
    if (value !== null) {
      localStorage.setItem('token', value);
      setGlobalRequestHeader('Authorization', `Token ${value}`);
      touchActivity(true);
    } else {
      localStorage.removeItem('token');
      setGlobalRequestHeader('Authorization', undefined);
      clearActivity();
    }
  }

  function logIn(userData) {
    user.value = userData;
    loggedIn.value = true;
  }

  // Loads the signed-in user from the server. Returns false if the request failed.
  // A 401 also triggers the global handler, which signs the user out.
  async function fetchMe() {
    const response = await api({ url: 'me' });
    if (!response.ok) return false;
    user.value = response.body.user;
    roles.value = response.body.roles;
    return true;
  }

  async function logInAPI(credentials) {
    return api({ url: 'login', method: 'POST', json: credentials });
  }

  async function updateUser(fields) {
    const response = await api({
      url: `users/${user.value.id}`,
      method: 'PATCH',
      json: fields,
    });
    if (response.ok) {
      user.value = { ...user.value, ...fields };
    }
    return response;
  }

  async function changePassword(currentPassword, newPassword) {
    return api({
      url: 'me/password',
      method: 'POST',
      json: { currentPassword, newPassword },
    });
  }

  // Ends every session, including this one, then clears local state.
  async function logOutAll() {
    const response = await api({ url: 'logout/all', method: 'POST' });
    if (response.ok) clearSession();
    return response;
  }

  // Drops all local auth state without contacting the server.
  function clearSession() {
    loggedIn.value = false;
    user.value = null;
    roles.value = [];
    setToken(null);
  }

  async function logOut() {
    const response = await api({ url: 'logout', method: 'POST' });
    clearSession();
    return response;
  }

  // Signs out after the idle timeout. The 401 redirect is skipped here, because the
  // caller is already sending the user to the login page with a reason.
  async function endIdleSession() {
    await api({ url: 'logout', method: 'POST', handleUnauthorized: false });
    clearSession();
  }

  return {
    token,
    loggedIn,
    user,
    roles,
    isAdmin,
    setToken,
    logIn,
    fetchMe,
    logInAPI,
    logOut,
    endIdleSession,
    logOutAll,
    updateUser,
    changePassword,
    clearSession,
  };
});
