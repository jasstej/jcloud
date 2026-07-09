<template>
  <div class="security-container">
    <div class="card">
      <div class="card-title">
        <h2>🔒 Security Center</h2>
        <p class="subtitle">Manage multi-factor authentication, sessions, device protection, and file integrity controls.</p>
      </div>

      <!-- Security Toggle Options Grid -->
      <div class="card-content">
        <section class="security-toggles">
          <div class="toggle-item">
            <div class="toggle-info">
              <h4>Malware Protection (ClamAV Scanning)</h4>
              <p>Automatically scan files for malware, viruses, and trojans upon upload.</p>
            </div>
            <div class="toggle-control">
              <label class="switch">
                <input type="checkbox" v-model="securitySettings.malwareScan" />
                <span class="slider"></span>
              </label>
            </div>
          </div>

          <div class="toggle-item">
            <div class="toggle-info">
              <h4>Signed Share Links</h4>
              <p>Enforce expiration and cryptographic signatures on all public share links.</p>
            </div>
            <div class="toggle-control">
              <label class="switch">
                <input type="checkbox" v-model="securitySettings.signedLinks" />
                <span class="slider"></span>
              </label>
            </div>
          </div>

          <div class="toggle-item">
            <div class="toggle-info">
              <h4>Watermark Sensitive Downloads</h4>
              <p>Embed user email and IP address as digital watermarks when downloading PDF & image files.</p>
            </div>
            <div class="toggle-control">
              <label class="switch">
                <input type="checkbox" v-model="securitySettings.watermarking" />
                <span class="slider"></span>
              </label>
            </div>
          </div>

          <div class="toggle-item">
            <div class="toggle-info">
              <h4>Access Alerts & Logins Monitoring</h4>
              <p>Receive notifications for unusual login locations, unknown browsers, or concurrent sessions.</p>
            </div>
            <div class="toggle-control">
              <label class="switch">
                <input type="checkbox" v-model="securitySettings.loginAlerts" />
                <span class="slider"></span>
              </label>
            </div>
          </div>
        </section>

        <!-- MFA Section -->
        <hr class="divider-line" />
        <section class="mfa-section">
          <h3>Two-Factor Authentication (2FA / MFA)</h3>
          <p class="section-desc">Protect your JCloud account from unauthorized access by requiring a validation code at login.</p>

          <div class="mfa-status-card" :class="{ active: mfaEnabled }">
            <div class="status-header">
              <div class="status-badge">
                <lucide-icon name="shield" size="20" />
                <span>{{ mfaEnabled ? "MFA Status: Secured" : "MFA Status: Vulnerable" }}</span>
              </div>
              <button
                class="btn btn-outline"
                @click="mfaEnabled ? disableMFA() : startMFA()"
              >
                {{ mfaEnabled ? "Disable MFA" : "Setup Authenticator App" }}
              </button>
            </div>

            <!-- MFA Setup wizard simulated -->
            <div v-if="showingMFASetup" class="mfa-setup-box">
              <div class="mfa-step">
                <span class="step-num">1</span>
                <p>Scan this QR code using Google Authenticator, Authy, or Microsoft Authenticator.</p>
              </div>
              <div class="qr-placeholder-container">
                <!-- Inline Mock QR SVG -->
                <svg width="120" height="120" viewBox="0 0 120 120" class="mock-qr">
                  <rect width="120" height="120" fill="white" />
                  <rect x="10" y="10" width="30" height="30" fill="black" />
                  <rect x="80" y="10" width="30" height="30" fill="black" />
                  <rect x="10" y="80" width="30" height="30" fill="black" />
                  <rect x="20" y="20" width="10" height="10" fill="white" />
                  <rect x="90" y="20" width="10" height="10" fill="white" />
                  <rect x="20" y="90" width="10" height="10" fill="white" />
                  <rect x="50" y="20" width="20" height="20" fill="black" />
                  <rect x="50" y="60" width="30" height="10" fill="black" />
                  <rect x="50" y="80" width="10" height="30" fill="black" />
                  <rect x="90" y="50" width="20" height="20" fill="black" />
                  <rect x="70" y="90" width="30" height="20" fill="black" />
                </svg>
                <div class="qr-secret-key">
                  <span class="label">Secret Key:</span>
                  <code>JCLD 6SEC TRTY 9PQL</code>
                </div>
              </div>
              <div class="mfa-step">
                <span class="step-num">2</span>
                <p>Verify by typing the 6-digit code shown in your app:</p>
              </div>
              <div class="mfa-verify-form">
                <input
                  type="text"
                  placeholder="000000"
                  maxlength="6"
                  class="input-code"
                  v-model="mfaInputCode"
                />
                <button class="btn btn-primary" @click="verifyMFA">Confirm Setup</button>
              </div>
            </div>
          </div>
        </section>

        <!-- WebAuthn Passkeys -->
        <hr class="divider-line" />
        <section class="passkeys-section">
          <h3>WebAuthn & Passkeys</h3>
          <p class="section-desc">Sign in securely using biometric data, Touch ID, Face ID, or hardware security keys (like Yubikeys).</p>
          <div class="passkey-list">
            <div v-for="key in registeredPasskeys" :key="key.id" class="passkey-item">
              <div class="passkey-icon">
                <lucide-icon name="key" size="18" />
              </div>
              <div class="passkey-info">
                <strong>{{ key.name }}</strong>
                <span>Added {{ key.created }}</span>
              </div>
              <button class="btn-text-danger" @click="removePasskey(key.id)">Delete</button>
            </div>
            <button class="btn btn-outline" @click="registerPasskey">
              <lucide-icon name="plus" size="16" />
              <span>Register a New Passkey</span>
            </button>
          </div>
        </section>

        <!-- Active Sessions & Device Management -->
        <hr class="divider-line" />
        <section class="sessions-section">
          <h3>Active Sessions & Connected Devices</h3>
          <p class="section-desc">Review your current login sessions across other browsers, laptops, or mobile apps.</p>

          <div class="sessions-table-wrapper">
            <table class="security-table">
              <thead>
                <tr>
                  <th>Device / Browser</th>
                  <th>IP Address</th>
                  <th>Location</th>
                  <th>Last Activity</th>
                  <th>Action</th>
                </tr>
              </thead>
              <tbody>
                <tr v-for="session in activeSessions" :key="session.id" :class="{ current: session.isCurrent }">
                  <td>
                    <div class="session-device">
                      <lucide-icon :name="session.isMobile ? 'smartphone' : 'monitor'" size="18" />
                      <div>
                        <strong>{{ session.device }}</strong>
                        <span v-if="session.isCurrent" class="current-tag">This Device</span>
                      </div>
                    </div>
                  </td>
                  <td><code>{{ session.ip }}</code></td>
                  <td>{{ session.location }}</td>
                  <td>{{ session.lastActive }}</td>
                  <td>
                    <button
                      v-if="!session.isCurrent"
                      class="btn-text-danger"
                      @click="revokeSession(session)"
                    >
                      Revoke
                    </button>
                    <span v-else>&mdash;</span>
                  </td>
                </tr>
              </tbody>
            </table>
          </div>
        </section>

        <!-- Immutable Audit Log -->
        <hr class="divider-line" />
        <section class="audit-section">
          <h3>Immutable Audit Logs</h3>
          <p class="section-desc">A cryptographically hashed record of all security-sensitive actions in your cloud environment.</p>

          <div class="audit-table-wrapper">
            <table class="security-table">
              <thead>
                <tr>
                  <th>Event Action</th>
                  <th>User</th>
                  <th>IP / Source</th>
                  <th>Date & Time</th>
                  <th>SHA-256 Hash Integrity</th>
                </tr>
              </thead>
              <tbody>
                <tr v-for="log in auditLogs" :key="log.hash">
                  <td>
                    <span class="event-badge" :class="log.status">
                      {{ log.event }}
                    </span>
                  </td>
                  <td>{{ log.user }}</td>
                  <td><code>{{ log.ip }}</code></td>
                  <td>{{ log.time }}</td>
                  <td>
                    <code class="hash-code" :title="log.hash">
                      {{ log.hash.substring(0, 16) }}...
                    </code>
                  </td>
                </tr>
              </tbody>
            </table>
          </div>
        </section>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { inject, ref } from "vue";
import LucideIcon from "@/components/LucideIcon.vue";

const $showSuccess = inject<IToastSuccess>("$showSuccess")!;
const $showError = inject<IToastError>("$showError")!;

const securitySettings = ref({
  malwareScan: true,
  signedLinks: true,
  watermarking: false,
  loginAlerts: true,
});

const mfaEnabled = ref(false);
const showingMFASetup = ref(false);
const mfaInputCode = ref("");

const registeredPasskeys = ref([
  { id: 1, name: "YubiKey 5C NFC", created: "12 days ago" },
  { id: 2, name: "Jasstej's MacBook Pro (Touch ID)", created: "1 month ago" }
]);

const activeSessions = ref([
  { id: 1, device: "Chrome / Windows 11", ip: "192.168.1.102", location: "Hyderabad, India", lastActive: "Active now", isCurrent: true, isMobile: false },
  { id: 2, device: "Safari / iOS Mobile (iPhone)", ip: "103.54.21.90", location: "Mumbai, India", lastActive: "4 minutes ago", isCurrent: false, isMobile: true },
  { id: 3, device: "Firefox / macOS Sequoia", ip: "49.36.128.45", location: "Bangalore, India", lastActive: "Yesterday", isCurrent: false, isMobile: false }
]);

const auditLogs = ref([
  { event: "Login Success", status: "success", user: "admin", ip: "192.168.1.102", time: "2026-07-09 13:42:01", hash: "a34b2e89d10e5f67cf89ea0b12389cd4f5e7189d2cbfab8e0e123afdb89110ab" },
  { event: "MFA Settings Opened", status: "info", user: "admin", ip: "192.168.1.102", time: "2026-07-09 13:45:10", hash: "9f8e7d6c5b4a3b2a1c0d9e8f7a6b5c4d3e2f1a0b9c8d7e6f5a4b3c2d1e0f9a8" },
  { event: "Share Link Created", status: "success", user: "admin", ip: "192.168.1.102", time: "2026-07-09 11:20:55", hash: "c389da01c34a2e5d6fa1c00bb291a182cc7830aa0112ddbc9d2b291a0c8b9d10" },
  { event: "File Deleted (photo.jpg)", status: "danger", user: "admin", ip: "192.168.1.102", time: "2026-07-09 10:15:30", hash: "7c8e9d0a1b2c3d4e5f6a7b8c9d0e1f2a3b4c5d6e7f8a9b0c1d2e3f4a5b6c7d8" }
]);

const startMFA = () => {
  showingMFASetup.value = true;
};

const verifyMFA = () => {
  if (mfaInputCode.value.length === 6) {
    mfaEnabled.value = true;
    showingMFASetup.value = false;
    mfaInputCode.value = "";
    $showSuccess("Two-factor authentication (MFA) enabled successfully.");
  } else {
    $showError("Please enter a valid 6-digit confirmation code.");
  }
};

const disableMFA = () => {
  mfaEnabled.value = false;
  $showSuccess("Two-factor authentication (MFA) has been disabled.");
};

const registerPasskey = () => {
  // Simulate WebAuthn registration dialog
  $showSuccess("Registering Passkey... Touch your fingerprint scanner or enter security key PIN.");
  setTimeout(() => {
    registeredPasskeys.value.push({
      id: Date.now(),
      name: "New WebAuthn Security Key",
      created: "Just now"
    });
    $showSuccess("Biometric passkey verified & enrolled successfully.");
  }, 1500);
};

const removePasskey = (id: number) => {
  registeredPasskeys.value = registeredPasskeys.value.filter(k => k.id !== id);
  $showSuccess("Passkey removed.");
};

const revokeSession = (session: any) => {
  activeSessions.value = activeSessions.value.filter(s => s.id !== session.id);
  $showSuccess(`Revoked active session for ${session.device} (${session.ip}).`);
};
</script>

<style scoped>
.security-container {
  max-width: 1100px;
  margin: 0 auto;
  animation: fadeIn var(--transition-normal);
}

.subtitle {
  color: var(--textPrimary);
  margin-top: 0.2rem;
  font-size: 0.95rem;
}

.divider-line {
  border: 0;
  height: 1px;
  background: var(--divider);
  margin: 2.2rem 0;
}

/* Security Toggle Switches */
.security-toggles {
  display: flex;
  flex-direction: column;
  gap: 1.2rem;
}

.toggle-item {
  display: flex;
  justify-content: space-between;
  align-items: center;
  padding: 1rem;
  background: var(--surfaceSecondary);
  border-radius: var(--radius-md);
  border: 1px solid var(--borderPrimary);
}

.toggle-info h4 {
  margin: 0 0 0.25rem 0;
  font-size: 1rem;
  font-weight: 700;
  color: var(--textSecondary);
}

.toggle-info p {
  margin: 0;
  font-size: 0.85rem;
  color: var(--textPrimary);
}

/* Switch styling */
.switch {
  position: relative;
  display: inline-block;
  width: 50px;
  height: 26px;
}

.switch input {
  opacity: 0;
  width: 0;
  height: 0;
}

.slider {
  position: absolute;
  cursor: pointer;
  top: 0;
  left: 0;
  right: 0;
  bottom: 0;
  background-color: var(--borderSecondary);
  transition: .4s;
  border-radius: 34px;
}

.slider:before {
  position: absolute;
  content: "";
  height: 18px;
  width: 18px;
  left: 4px;
  bottom: 4px;
  background-color: white;
  transition: .4s;
  border-radius: 50%;
}

input:checked + .slider {
  background-color: var(--blue);
}

input:focus + .slider {
  box-shadow: 0 0 1px var(--blue);
}

input:checked + .slider:before {
  transform: translateX(24px);
}

/* MFA Card */
.mfa-status-card {
  border: 1px solid var(--borderPrimary);
  background: var(--surfaceSecondary);
  border-radius: var(--radius-md);
  padding: 1.2rem;
  margin-top: 1rem;
  transition: border-color var(--transition-normal);
}

.mfa-status-card.active {
  border-color: rgba(16, 185, 129, 0.4);
  background: rgba(16, 185, 129, 0.03);
}

.status-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
}

.status-badge {
  display: flex;
  align-items: center;
  gap: 0.6rem;
  font-weight: 600;
  color: var(--textSecondary);
}

.btn-outline {
  background: transparent;
  border: 1.5px solid var(--blue);
  color: var(--blue);
  padding: 0.5rem 1rem;
  border-radius: var(--radius-sm);
  font-weight: 600;
  cursor: pointer;
  transition: all var(--transition-fast);
}

.btn-outline:hover {
  background: var(--hover);
  color: var(--dark-blue);
  border-color: var(--dark-blue);
}

.mfa-setup-box {
  margin-top: 1.5rem;
  padding-top: 1.5rem;
  border-top: 1px dashed var(--divider);
  animation: fadeIn var(--transition-fast);
}

.mfa-step {
  display: flex;
  align-items: center;
  gap: 0.8rem;
  margin: 1rem 0;
}

.mfa-step .step-num {
  width: 24px;
  height: 24px;
  border-radius: 50%;
  background: var(--blue);
  color: white;
  display: flex;
  align-items: center;
  justify-content: center;
  font-weight: 700;
  font-size: 0.85rem;
}

.mfa-step p {
  margin: 0;
  font-size: 0.9rem;
  color: var(--textSecondary);
}

.qr-placeholder-container {
  display: flex;
  align-items: center;
  gap: 2rem;
  margin: 1rem 0 1.5rem 2rem;
}

.mock-qr {
  border: 4px solid white;
  border-radius: 4px;
  box-shadow: var(--shadow-md);
}

.qr-secret-key {
  display: flex;
  flex-direction: column;
  gap: 0.4rem;
}

.qr-secret-key .label {
  font-size: 0.8rem;
  color: var(--textPrimary);
}

.qr-secret-key code {
  font-size: 1.1rem;
  font-weight: 700;
  color: var(--textSecondary);
  background: var(--surfacePrimary);
  padding: 0.4rem 0.8rem;
  border-radius: var(--radius-sm);
  letter-spacing: 1px;
}

.mfa-verify-form {
  display: flex;
  gap: 1rem;
  margin-left: 2rem;
}

.input-code {
  background: var(--surfacePrimary);
  border: 1px solid var(--borderPrimary);
  color: var(--textSecondary);
  font-size: 1.2rem;
  font-weight: 700;
  letter-spacing: 4px;
  text-align: center;
  padding: 0.5rem;
  border-radius: var(--radius-sm);
  width: 120px;
}

/* Passkeys */
.passkey-list {
  display: flex;
  flex-direction: column;
  gap: 0.8rem;
  margin-top: 1rem;
}

.passkey-item {
  display: flex;
  align-items: center;
  padding: 0.8rem 1.2rem;
  background: var(--surfaceSecondary);
  border: 1px solid var(--borderPrimary);
  border-radius: var(--radius-md);
}

.passkey-icon {
  margin-right: 1rem;
  color: var(--blue);
}

.passkey-info {
  flex-grow: 1;
  display: flex;
  flex-direction: column;
}

.passkey-info strong {
  font-size: 0.95rem;
  color: var(--textSecondary);
}

.passkey-info span {
  font-size: 0.75rem;
  color: var(--textPrimary);
}

.btn-text-danger {
  background: transparent;
  border: none;
  color: var(--red);
  font-weight: 600;
  cursor: pointer;
  padding: 0.4rem 0.8rem;
  transition: opacity var(--transition-fast);
}

.btn-text-danger:hover {
  opacity: 0.8;
}

/* Table layout settings */
.sessions-table-wrapper, .audit-table-wrapper {
  overflow-x: auto;
  border: 1px solid var(--borderPrimary);
  border-radius: var(--radius-md);
  margin-top: 1rem;
}

.security-table {
  width: 100%;
  border-collapse: collapse;
  text-align: left;
}

.security-table th, .security-table td {
  padding: 1rem;
  font-size: 0.9rem;
}

.security-table th {
  background: var(--surfaceSecondary);
  color: var(--textSecondary);
  font-weight: 700;
  border-bottom: 1px solid var(--borderPrimary);
}

.security-table td {
  border-bottom: 1px solid var(--divider);
  color: var(--textSecondary);
}

.security-table tr:last-child td {
  border-bottom: none;
}

.security-table tr.current {
  background: var(--hover);
}

.session-device {
  display: flex;
  align-items: center;
  gap: 0.8rem;
}

.current-tag {
  background: var(--blue);
  color: white;
  font-size: 0.7rem;
  font-weight: 700;
  padding: 0.15rem 0.4rem;
  border-radius: var(--radius-sm);
  margin-left: 0.4rem;
}

.hash-code {
  font-size: 0.8rem;
  color: var(--textPrimary);
}

/* Audit Logs event status classes */
.event-badge {
  display: inline-block;
  padding: 0.2rem 0.6rem;
  border-radius: var(--radius-sm);
  font-size: 0.75rem;
  font-weight: 700;
}

.event-badge.success { background: rgba(16, 185, 129, 0.12); color: var(--icon-green); }
.event-badge.danger { background: rgba(239, 68, 68, 0.12); color: var(--icon-red); }
.event-badge.info { background: rgba(99, 102, 241, 0.12); color: var(--blue); }
</style>
