import { createRouter, createWebHistory } from "vue-router";
import { getToken } from "@/api/client";

const routes = [
  { path: "/", name: "home", component: () => import("@/views/Home.vue") },
  { path: "/archive", redirect: "/" },
  { path: "/links", redirect: { path: "/about", hash: "#links" } },
  { path: "/about", name: "about", component: () => import("@/views/About.vue") },
  { path: "/login", name: "login", component: () => import("@/views/Login.vue") },
  { path: "/register", name: "register", component: () => import("@/views/Register.vue") },
  { path: "/profile", name: "profile", component: () => import("@/views/Profile.vue"), meta: { auth: true } },
  { path: "/verify-email", name: "verify-email", component: () => import("@/views/VerifyEmail.vue") },
  { path: "/write", name: "write", component: () => import("@/views/Write.vue"), meta: { auth: true } },
  { path: "/p/:id", name: "post", component: () => import("@/views/Post.vue") },
  { path: "/:pathMatch(.*)*", name: "notfound", component: () => import("@/views/NotFound.vue") },
];

const router = createRouter({
  history: createWebHistory(),
  routes,
  linkActiveClass: "active",
  linkExactActiveClass: "active-exact",
  scrollBehavior() {
    return { top: 0 };
  },
});

router.beforeEach(async (to) => {
  if (!to.meta.auth) return true;
  if (getToken()) return true;
  const r = await fetch("/api/me", { credentials: "include" });
  if (r.ok) return true;
  return { name: "login", query: { next: to.fullPath } };
});

export default router;
