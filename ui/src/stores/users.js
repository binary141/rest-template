import { ref } from 'vue';
import { defineStore } from 'pinia';
import api, { setGlobalRequestHeader } from '@/utils/api';

export const useUsersStore = defineStore('users', () => {
  // Only the session token is persisted. The user is loaded from GET /me.
  // An older build stored the user in localStorage too, so remove that copy.
  localStorage.removeItem('user');

  const storedToken = localStorage.getItem('token');
  const token = ref(storedToken);
  const loggedIn = ref(storedToken !== null);
  const user = ref(null);

  // Restore auth header on page load
  if (storedToken) {
    setGlobalRequestHeader('Authorization', `Token ${storedToken}`);
  }

  function setToken(value) {
    token.value = value;
    if (value !== null) {
      localStorage.setItem('token', value);
      setGlobalRequestHeader('Authorization', `Token ${value}`);
    } else {
      localStorage.removeItem('token');
      setGlobalRequestHeader('Authorization', undefined);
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
    setToken(null);
  }

  async function logOut() {
    const response = await api({ url: 'logout', method: 'POST' });
    clearSession();
    return response;
  }

  return {
    token,
    loggedIn,
    user,
    setToken,
    logIn,
    fetchMe,
    logInAPI,
    logOut,
    logOutAll,
    updateUser,
    changePassword,
    clearSession,
  };
});
