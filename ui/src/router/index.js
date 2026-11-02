import { createRouter, createWebHistory } from 'vue-router';
import { useUsersStore } from '@/stores/users';
import { setUnauthorizedHandler } from '@/utils/api';
import { isIdleExpired } from '@/utils/session';

const router = createRouter({
  history: createWebHistory(),
  routes: [
    {
      path: '/',
      name: 'home',
      component: () => import('@/views/HomePage.vue'),
    },
    {
      path: '/login',
      name: 'login',
      component: () => import('@/views/LoginPage.vue'),
      meta: { allowAnonymous: true },
    },
    {
      path: '/account',
      name: 'account',
      component: () => import('@/views/AccountPage.vue'),
    },
  ],
});

router.beforeEach(async (to) => {
  const store = useUsersStore();
  if (to.meta.allowAnonymous) return true;

  const loginRedirect = { name: 'login', query: { next: to.fullPath } };
  if (!store.loggedIn) return loginRedirect;

  // The user was idle past the server's session timeout (for example, the tab was closed or
  // left open overnight). Sign out here instead of waiting for a request to return 401.
  if (isIdleExpired()) {
    await store.endIdleSession();
    return { name: 'login', query: { next: to.fullPath, reason: 'expired' } };
  }

  // After a page reload the token is stored but the user is not, so load it from the server.
  if (!store.user && !(await store.fetchMe())) return loginRedirect;

  return true;
});

// Any 401 (expired or revoked session) sends the user to the login page,
// except when already on a public route like login, where 401 means bad credentials.
setUnauthorizedHandler(() => {
  const current = router.currentRoute.value;
  if (current.meta.allowAnonymous) return;

  useUsersStore().clearSession();
  router.push({ name: 'login', query: { next: current.fullPath } });
});

export default router;
