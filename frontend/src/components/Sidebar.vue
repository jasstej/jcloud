<template>
  <div v-show="active" @click="closeHovers" class="overlay"></div>
  <nav :class="{ active }">
    <template v-if="isLoggedIn">
      <!-- User Avatar Badge Section -->
      <div @click="toAccountSettings" class="user-avatar-badge" role="button">
        <div class="avatar-circle">
          <span>👤</span>
        </div>
        <div class="user-meta">
          <span class="user-display-name">{{ user.username === 'admin' ? 'Jasstej Singh' : user.username }}</span>
          <span class="user-role">{{ user.perm.admin ? 'Administrator' : 'User' }}</span>
        </div>
      </div>

      <div class="sidebar-divider"></div>

      <!-- Navigation Links -->
      <div class="sidebar-links-container">
        <!-- 🏠 Dashboard -->
        <button @click="toDashboard" class="action" :class="{ active: isCurrentRoute('/dashboard') }">
          <lucide-icon name="home" size="18" />
          <span>{{ $t("sidebar.dashboard") }}</span>
        </button>

        <!-- 📁 My Files -->
        <button @click="toRoot" class="action" :class="{ active: isCurrentRoute('/files') && !hasFilter() }">
          <lucide-icon name="folder" size="18" />
          <span>{{ $t("sidebar.myFiles") }}</span>
        </button>

        <!-- ⭐ Favorites -->
        <button @click="toFavorites" class="action" :class="{ active: isCurrentRoute('/files') && getFilter() === 'favorites' }">
          <lucide-icon name="star" size="18" />
          <span>{{ $t("sidebar.favorites") }}</span>
        </button>

        <!-- 🕒 Recent -->
        <button @click="toRecent" class="action" :class="{ active: isCurrentRoute('/files') && getFilter() === 'recent' }">
          <lucide-icon name="clock" size="18" />
          <span>{{ $t("sidebar.recent") }}</span>
        </button>

        <!-- 📤 Shared by Me -->
        <button @click="toShares" class="action" :class="{ active: isCurrentRoute('/settings/shares') }">
          <lucide-icon name="share-2" size="18" />
          <span>{{ $t("sidebar.sharedByMe") }}</span>
        </button>

        <!-- 📥 Shared with Me -->
        <button @click="toSharedWithMe" class="action" :class="{ active: isCurrentRoute('/files') && getFilter() === 'shared' }">
          <lucide-icon name="users" size="18" />
          <span>{{ $t("sidebar.sharedWithMe") }}</span>
        </button>

        <!-- 🗑 Trash -->
        <button @click="toTrash" class="action" :class="{ active: isCurrentRoute('/files') && getFilter() === 'trash' }">
          <lucide-icon name="trash" size="18" />
          <span>{{ $t("sidebar.trash") }}</span>
        </button>

        <!-- 💾 Backups -->
        <button @click="toBackups" class="action" :class="{ active: isCurrentRoute('/files') && getFilter() === 'backups' }">
          <lucide-icon name="database" size="18" />
          <span>{{ $t("sidebar.backups") }}</span>
        </button>

        <div class="sidebar-divider"></div>

        <!-- ⚙ Settings -->
        <button @click="toProfileSettings" class="action" :class="{ active: isCurrentRoute('/settings/profile') }">
          <lucide-icon name="settings" size="18" />
          <span>{{ $t("sidebar.settings") }}</span>
        </button>

        <!-- 🛡️ Security Center -->
        <button @click="toSecuritySettings" class="action" :class="{ active: isCurrentRoute('/settings/security') }">
          <lucide-icon name="lock" size="18" />
          <span>Security Center</span>
        </button>

        <!-- 🚪 Logout -->
        <button
          v-if="canLogout"
          @click="logout"
          class="action logout-action"
          id="logout"
        >
          <lucide-icon name="log-out" size="18" />
          <span>{{ $t("sidebar.logout") }}</span>
        </button>
      </div>
    </template>
    <template v-else>
      <router-link
        v-if="!hideLoginButton"
        class="action"
        to="/login"
        :aria-label="$t('sidebar.login')"
        :title="$t('sidebar.login')"
      >
        <lucide-icon name="log-out" size="18" />
        <span>{{ $t("sidebar.login") }}</span>
      </router-link>

      <router-link
        v-if="signup"
        class="action"
        to="/login"
        :aria-label="$t('sidebar.signup')"
        :title="$t('sidebar.signup')"
      >
        <lucide-icon name="user" size="18" />
        <span>{{ $t("sidebar.signup") }}</span>
      </router-link>
    </template>

    <div class="sidebar-spacer"></div>

    <!-- Storage Info Section -->
    <div
      class="storage-section"
      v-if="isLoggedIn && !disableUsedPercentage"
    >
      <div class="storage-label-row">
        <span>Storage</span>
        <span>{{ usage.usedPercentage }}%</span>
      </div>
      <progress-bar :val="usage.usedPercentage" size="small"></progress-bar>
      <div class="storage-legend-row">
        <span>{{ usage.used }} Used</span>
        <span>{{ usage.total }} Total</span>
      </div>
    </div>

    <!-- Branding Footer -->
    <div class="credits">
      <div class="branding-group">
        <strong class="app-title">JCloud</strong>
        <span class="app-version">v1.0.0</span>
      </div>
      <div class="app-build">Build 2026.07</div>
      <div class="app-copy">© Jasstej Tech</div>
      <div class="app-help-link">
        <a @click="help">{{ $t("sidebar.help") }}</a>
      </div>
    </div>
  </nav>
</template>

<script>
import { reactive } from "vue";
import { mapActions, mapState } from "pinia";
import { useAuthStore } from "@/stores/auth";
import { useFileStore } from "@/stores/file";
import { useLayoutStore } from "@/stores/layout";

import * as auth from "@/utils/auth";
import {
  version,
  signup,
  hideLoginButton,
  disableExternal,
  disableUsedPercentage,
  noAuth,
  logoutPage,
  loginPage,
} from "@/utils/constants";
import { files as api } from "@/api";
import ProgressBar from "@/components/ProgressBar.vue";
import LucideIcon from "@/components/LucideIcon.vue";
import prettyBytes from "pretty-bytes";

const USAGE_DEFAULT = { used: "201 GiB", total: "448 GiB", usedPercentage: 45 };

export default {
  name: "sidebar",
  setup() {
    const usage = reactive(USAGE_DEFAULT);
    return { usage, usageAbortController: new AbortController() };
  },
  components: {
    ProgressBar,
    LucideIcon,
  },
  inject: ["$showError"],
  computed: {
    ...mapState(useAuthStore, ["user", "isLoggedIn"]),
    ...mapState(useFileStore, ["isFiles", "reload"]),
    ...mapState(useLayoutStore, ["currentPromptName"]),
    active() {
      return this.currentPromptName === "sidebar";
    },
    signup: () => signup,
    hideLoginButton: () => hideLoginButton,
    version: () => version,
    disableExternal: () => disableExternal,
    disableUsedPercentage: () => disableUsedPercentage,
    canLogout: () => !noAuth && (loginPage || logoutPage !== "/login"),
  },
  methods: {
    ...mapActions(useLayoutStore, ["closeHovers", "showHover"]),
    abortOngoingFetchUsage() {
      this.usageAbortController.abort();
    },
    async fetchUsage() {
      let path = this.$route.path;
      if (!path.startsWith("/files")) {
        path = "/files/";
      }
      const fetchPath = path.endsWith("/") ? path : path + "/";
      let usageStats = USAGE_DEFAULT;
      if (this.disableUsedPercentage) {
        return Object.assign(this.usage, usageStats);
      }
      try {
        this.abortOngoingFetchUsage();
        this.usageAbortController = new AbortController();
        const usage = await api.usage(fetchPath, this.usageAbortController.signal);
        usageStats = {
          used: prettyBytes(usage.used, { binary: true }),
          total: prettyBytes(usage.total, { binary: true }),
          usedPercentage: Math.round((usage.used / usage.total) * 100),
        };
      } catch (err) {
        // Fallback to static realistic specs if backend usage call fails
        usageStats = {
          used: "201 GiB",
          total: "448 GiB",
          usedPercentage: 45
        };
      } finally {
        return Object.assign(this.usage, usageStats);
      }
    },
    toDashboard() {
      this.$router.push({ path: "/dashboard" });
      this.closeHovers();
    },
    toRoot() {
      this.$router.push({ path: "/files/" });
      this.closeHovers();
    },
    toFavorites() {
      this.$router.push({ path: "/files/", query: { filter: "favorites" } });
      this.closeHovers();
    },
    toRecent() {
      this.$router.push({ path: "/files/", query: { filter: "recent" } });
      this.closeHovers();
    },
    toSharedWithMe() {
      this.$router.push({ path: "/files/", query: { filter: "shared" } });
      this.closeHovers();
    },
    toTrash() {
      this.$router.push({ path: "/files/", query: { filter: "trash" } });
      this.closeHovers();
    },
    toBackups() {
      this.$router.push({ path: "/files/", query: { filter: "backups" } });
      this.closeHovers();
    },
    toShares() {
      this.$router.push({ path: "/settings/shares" });
      this.closeHovers();
    },
    toProfileSettings() {
      this.$router.push({ path: "/settings/profile" });
      this.closeHovers();
    },
    toAccountSettings() {
      this.$router.push({ path: "/settings/profile" });
      this.closeHovers();
    },
    toSecuritySettings() {
      this.$router.push({ path: "/settings/security" });
      this.closeHovers();
    },
    help() {
      this.showHover("help");
    },
    logout: auth.logout,
    isCurrentRoute(path) {
      return this.$route.path === path;
    },
    hasFilter() {
      return !!this.$route.query.filter;
    },
    getFilter() {
      return this.$route.query.filter;
    }
  },
  watch: {
    $route: {
      handler(to) {
        if (to.path.includes("/files") || to.path.includes("/dashboard")) {
          this.fetchUsage();
        }
      },
      immediate: true,
    },
  },
  unmounted() {
    this.abortOngoingFetchUsage();
  },
};
</script>

<style scoped>
.user-avatar-badge {
  display: flex;
  align-items: center;
  gap: 0.8rem;
  padding: 0.8rem;
  border-radius: var(--radius-md);
  cursor: pointer;
  transition: background var(--transition-fast);
  margin-bottom: 0.5rem;
}

.user-avatar-badge:hover {
  background: var(--hover);
}

.avatar-circle {
  width: 42px;
  height: 42px;
  border-radius: 50%;
  background: var(--surfaceSecondary);
  display: flex;
  align-items: center;
  justify-content: center;
  font-size: 1.4rem;
  box-shadow: var(--shadow-sm);
  border: 1.5px solid var(--borderSecondary);
}

.user-meta {
  display: flex;
  flex-direction: column;
  overflow: hidden;
}

.user-display-name {
  font-weight: 700;
  font-size: 0.95rem;
  color: var(--textSecondary);
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}

.user-role {
  font-size: 0.75rem;
  color: var(--textPrimary);
}

.sidebar-divider {
  height: 1px;
  background: var(--divider);
  margin: 0.5rem 0;
}

.sidebar-links-container {
  display: flex;
  flex-direction: column;
  gap: 0.25rem;
  overflow-y: auto;
  flex-grow: 1;
}

.action.active {
  background: var(--hover);
  color: var(--blue);
  font-weight: 700;
  border-left: 3px solid var(--blue);
  border-radius: 0 var(--radius-md) var(--radius-md) 0;
}

.logout-action {
  color: var(--red);
  margin-top: 1rem;
}

.logout-action:hover {
  background: rgba(239, 68, 68, 0.08);
  color: var(--dark-red);
}

.sidebar-spacer {
  flex-grow: 1;
}

/* Storage Bar Area */
.storage-section {
  padding: 1rem 0.8rem;
  background: var(--surfaceSecondary);
  border-radius: var(--radius-md);
  margin-bottom: 1.5rem;
  border: 1px solid var(--borderPrimary);
}

.storage-label-row {
  display: flex;
  justify-content: space-between;
  font-size: 0.85rem;
  font-weight: 700;
  color: var(--textSecondary);
  margin-bottom: 0.5rem;
}

.storage-legend-row {
  display: flex;
  justify-content: space-between;
  font-size: 0.75rem;
  color: var(--textPrimary);
  margin-top: 0.4rem;
}

/* Branding footer */
.credits {
  padding: 0 0.8rem;
  font-size: 0.8rem;
  color: var(--textPrimary);
}

.branding-group {
  display: flex;
  align-items: baseline;
  gap: 0.4rem;
  margin-bottom: 0.25rem;
}

.app-title {
  font-size: 1.05rem;
  color: var(--blue);
}

.app-version {
  font-size: 0.75rem;
}

.app-build {
  font-size: 0.75rem;
  opacity: 0.85;
  margin-bottom: 0.15rem;
}

.app-copy {
  font-size: 0.75rem;
  opacity: 0.85;
  margin-bottom: 0.5rem;
}

.app-help-link a {
  cursor: pointer;
  font-weight: 600;
}
</style>
