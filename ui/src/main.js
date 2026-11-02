import { createApp } from 'vue';
import { createPinia } from 'pinia';
import App from './App.vue';
import router from './router';
import { startSessionWatch } from './utils/session';
import { useUsersStore } from './stores/users';
import './assets/main.css';

const app = createApp(App);
app.use(createPinia());
app.use(router);
app.mount('#app');

const store = useUsersStore();
let expiring = false;

startSessionWatch({
  isSignedIn: () => store.loggedIn,
  onExpire: async () => {
    if (expiring) return;
    expiring = true;
    await store.endIdleSession();
    await router.push({ name: 'login', query: { reason: 'expired' } });
    expiring = false;
  },
  keepAlive: () => store.fetchMe(),
});
