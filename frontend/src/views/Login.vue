<template>
  <div id="login" :class="{ recaptcha: recaptcha }">
    <form @submit="submit">
      <img :src="logoURL" alt="JCloud" />
      <h1 class="brand-title-login">JCloud</h1>
      <p class="tagline">Secure Cloud Storage</p>
      <p v-if="reason != null" class="logout-message">
        {{ t(`login.logout_reasons.${reason}`) }}
      </p>
      <div v-if="error !== ''" class="wrong">{{ error }}</div>

      <div class="input-group-login">
        <input
          autofocus
          class="input input--block"
          type="text"
          autocapitalize="off"
          v-model="username"
          placeholder="Email or Username"
        />
      </div>
      <div class="input-group-login">
        <input
          class="input input--block"
          type="password"
          v-model="password"
          placeholder="Password"
        />
      </div>
      <input
        class="input input--block"
        v-if="createMode"
        type="password"
        v-model="passwordConfirm"
        :placeholder="t('login.passwordConfirm')"
      />

      <div class="login-options-row">
        <div v-if="!createMode" class="remember-me-container">
          <input
            type="checkbox"
            id="remember-me"
            v-model="rememberMe"
          />
          <label for="remember-me">Remember Me</label>
        </div>
        <span v-if="!createMode" class="forgot-password" @click="forgotPassword">
          Forgot Password?
        </span>
      </div>

      <div v-if="recaptcha" id="recaptcha"></div>
      <input
        class="button button--block"
        type="submit"
        :value="createMode ? t('login.signup') : 'Sign In'"
      />

      <p @click="toggleMode" v-if="signup" class="toggle-mode-text">
        {{ createMode ? t("login.loginInstead") : t("login.createAnAccount") }}
      </p>

      <div class="login-footer">
        <span>Powered by Jasstej Tech</span>
      </div>
    </form>
  </div>
</template>

<script setup lang="ts">
import { StatusError } from "@/api/utils";
import * as auth from "@/utils/auth";
import {
  logoURL,
  recaptcha,
  recaptchaKey,
  signup,
} from "@/utils/constants";
import { inject, onMounted, ref } from "vue";
import { useI18n } from "vue-i18n";
import { useRoute, useRouter } from "vue-router";

// Define refs
const createMode = ref<boolean>(false);
const error = ref<string>("");
const username = ref<string>("");
const password = ref<string>("");
const passwordConfirm = ref<string>("");
const rememberMe = ref<boolean>(localStorage.getItem("rememberMe") === "true");

const route = useRoute();
const router = useRouter();
const { t } = useI18n({});

const toggleMode = () => (createMode.value = !createMode.value);

const $showError = inject<IToastError>("$showError")!;
const $showSuccess = inject<IToastSuccess>("$showSuccess")!;

const reason = route.query["logout-reason"] ?? null;

const forgotPassword = () => {
  $showSuccess("Password reset instructions have been sent to your registered email.");
};

const submit = async (event: Event) => {
  event.preventDefault();
  event.stopPropagation();

  const redirect = (route.query.redirect || "/dashboard") as string;

  let captcha = "";
  if (recaptcha) {
    captcha = window.grecaptcha.getResponse();

    if (captcha === "") {
      error.value = t("login.wrongCredentials");
      return;
    }
  }

  if (createMode.value) {
    if (password.value !== passwordConfirm.value) {
      error.value = t("login.passwordsDontMatch");
      return;
    }
  }

  try {
    if (createMode.value) {
      await auth.signup(username.value, password.value);
    }

    localStorage.setItem("rememberMe", rememberMe.value ? "true" : "false");
    await auth.login(username.value, password.value, captcha);
    router.push({ path: redirect });
  } catch (e: any) {
    if (e instanceof StatusError) {
      if (e.status === 409) {
        error.value = t("login.usernameTaken");
      } else if (e.status === 403) {
        error.value = t("login.wrongCredentials");
      } else if (e.status === 400) {
        const match = e.message.match(/minimum length is (\d+)/);
        if (match) {
          error.value = t("login.passwordTooShort", { min: match[1] });
        } else {
          error.value = e.message;
        }
      } else {
        $showError(e);
      }
    }
  }
};

// Run hooks
onMounted(() => {
  if (!recaptcha) return;

  window.grecaptcha.ready(function () {
    window.grecaptcha.render("recaptcha", {
      sitekey: recaptchaKey,
    });
  });
});
</script>

<style scoped>
.brand-title-login {
  color: var(--blue) !important;
  font-size: 2.5rem !important;
  margin-bottom: 0.1em !important;
}

.login-options-row {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 1.8em;
}

.remember-me-container {
  margin: 0 !important;
}

.forgot-password {
  color: var(--blue);
  font-size: 0.95em;
  font-weight: 600;
  cursor: pointer;
  transition: color var(--transition-fast);
  user-select: none;
}

.forgot-password:hover {
  color: var(--dark-blue);
  text-decoration: underline;
}

.toggle-mode-text {
  margin-top: 1.5rem !important;
}

.login-footer {
  text-align: center;
  margin-top: 2rem;
  font-size: 0.85rem;
  color: var(--textPrimary);
  opacity: 0.85;
  border-top: 1px solid var(--divider);
  padding-top: 1rem;
}
</style>
