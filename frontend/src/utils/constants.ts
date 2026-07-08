const name: string = window.JCloud.Name || "JCloud";
const disableExternal: boolean = window.JCloud.DisableExternal;
const disableUsedPercentage: boolean = window.JCloud.DisableUsedPercentage;
const baseURL: string = window.JCloud.BaseURL;
const staticURL: string = window.JCloud.StaticURL;
const recaptcha: string = window.JCloud.ReCaptcha;
const recaptchaKey: string = window.JCloud.ReCaptchaKey;
const signup: boolean = window.JCloud.Signup;
const version: string = window.JCloud.Version;
const logoURL = `${staticURL}/img/logo.svg`;
const noAuth: boolean = window.JCloud.NoAuth;
const authMethod = window.JCloud.AuthMethod;
const logoutPage: string = window.JCloud.LogoutPage;
const loginPage: boolean = window.JCloud.LoginPage;
const theme: UserTheme = window.JCloud.Theme;
const enableThumbs: boolean = window.JCloud.EnableThumbs;
const resizePreview: boolean = window.JCloud.ResizePreview;
const enableExec: boolean = window.JCloud.EnableExec;
const tusSettings = window.JCloud.TusSettings;
const origin = window.location.origin;
const tusEndpoint = `/api/tus`;
const hideLoginButton = window.JCloud.HideLoginButton;

export {
  name,
  disableExternal,
  disableUsedPercentage,
  baseURL,
  logoURL,
  recaptcha,
  recaptchaKey,
  signup,
  version,
  noAuth,
  authMethod,
  logoutPage,
  loginPage,
  theme,
  enableThumbs,
  resizePreview,
  enableExec,
  tusSettings,
  origin,
  tusEndpoint,
  hideLoginButton,
};
