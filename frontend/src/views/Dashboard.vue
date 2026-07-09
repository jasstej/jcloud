<template>
  <div class="dashboard-container">
    <!-- Header Greeting -->
    <header class="dashboard-header">
      <div class="greeting-area">
        <h1>{{ greeting }}, {{ username }} 👋</h1>
        <p class="subtitle">Here is an overview of your cloud storage dashboard.</p>
      </div>
      <div class="header-actions">
        <button class="btn btn-primary" @click="triggerUpload">
          <lucide-icon name="upload" size="18" />
          <span>Upload File</span>
        </button>
      </div>
    </header>

    <!-- Stats Row -->
    <section class="stats-grid">
      <div class="stat-card">
        <div class="stat-icon folders">
          <lucide-icon name="folder" size="24" />
        </div>
        <div class="stat-details">
          <span class="stat-label">Folders</span>
          <span class="stat-value">124</span>
        </div>
      </div>
      <div class="stat-card">
        <div class="stat-icon files">
          <lucide-icon name="file-text" size="24" />
        </div>
        <div class="stat-details">
          <span class="stat-label">Files</span>
          <span class="stat-value">3,492</span>
        </div>
      </div>
      <div class="stat-card">
        <div class="stat-icon storage">
          <lucide-icon name="database" size="24" />
        </div>
        <div class="stat-details">
          <span class="stat-label">Storage</span>
          <span class="stat-value">201 GB</span>
        </div>
      </div>
      <div class="stat-card">
        <div class="stat-icon shared">
          <lucide-icon name="share-2" size="24" />
        </div>
        <div class="stat-details">
          <span class="stat-label">Shared Items</span>
          <span class="stat-value">128</span>
        </div>
      </div>
      <div class="stat-card">
        <div class="stat-icon uploads">
          <lucide-icon name="activity" size="24" />
        </div>
        <div class="stat-details">
          <span class="stat-label">Uploads Today</span>
          <span class="stat-value">14</span>
        </div>
      </div>
    </section>

    <!-- Main Content Area: Left & Right Panels -->
    <div class="dashboard-main-layout">
      <div class="layout-left">
        <!-- Storage Analytics Panel -->
        <section class="dashboard-card storage-card">
          <div class="card-header">
            <h3>Storage Usage</h3>
            <span class="percentage-badge">{{ storagePercentage }}% Used</span>
          </div>
          <div class="storage-progress-wrapper">
            <div class="storage-progress-bar">
              <div class="progress-fill" :style="{ width: storagePercentage + '%' }"></div>
            </div>
            <div class="storage-legend">
              <span class="used"><strong>201 GB</strong> Used</span>
              <span class="free"><strong>247 GB</strong> Free</span>
              <span class="total"><strong>448 GB</strong> Total</span>
            </div>
          </div>
        </section>

        <!-- Quick Upload Area -->
        <section
          class="dashboard-card upload-dropzone"
          :class="{ dragging: isDragging }"
          @dragover.prevent="onDragOver"
          @dragleave.prevent="onDragLeave"
          @drop.prevent="onDrop"
          @click="openFileSelector"
        >
          <div class="dropzone-content">
            <div class="upload-icon-circle">
              <lucide-icon name="upload" size="32" />
            </div>
            <h3>Drag & Drop files here</h3>
            <p>or click to browse your local files</p>
            <input
              type="file"
              ref="fileInput"
              style="display: none"
              multiple
              @change="handleFileSelect"
            />
          </div>
        </section>

        <!-- Recent Files -->
        <section class="dashboard-card recent-files-card">
          <div class="card-header">
            <h3>Recent Files</h3>
            <router-link to="/files/" class="see-all">See All Files</router-link>
          </div>
          <div class="recent-files-list" v-if="recentFiles.length > 0">
            <div
              v-for="file in recentFiles"
              :key="file.path"
              class="recent-file-item"
              @click="openFile(file)"
            >
              <div class="file-icon-box" :class="getFileClass(file)">
                <lucide-icon :name="getFileIcon(file)" size="20" />
              </div>
              <div class="file-details">
                <p class="file-name">{{ file.name }}</p>
                <p class="file-meta">
                  <span>{{ formatSize(file.size) }}</span>
                  <span class="dot">•</span>
                  <span>{{ formatTime(file.modified) }}</span>
                </p>
              </div>
              <div class="file-item-actions">
                <button class="btn-icon" @click.stop="downloadFile(file)">
                  <lucide-icon name="download" size="16" />
                </button>
              </div>
            </div>
          </div>
          <div class="empty-state" v-else>
            <lucide-icon name="folder" size="48" class="empty-icon" />
            <p>No files uploaded yet.</p>
          </div>
        </section>
      </div>

      <div class="layout-right">
        <!-- Shared With Me Quick List -->
        <section class="dashboard-card right-panel-card">
          <div class="card-header">
            <h3>Shared With Me</h3>
          </div>
          <div class="simple-list">
            <div v-for="item in sharedWithMe" :key="item.name" class="simple-item">
              <div class="simple-icon-box shared">
                <lucide-icon :name="getFileIcon(item)" size="18" />
              </div>
              <div class="simple-info">
                <p class="item-name">{{ item.name }}</p>
                <p class="item-owner">Shared by {{ item.owner }}</p>
              </div>
            </div>
          </div>
        </section>

        <!-- Recent Activity -->
        <section class="dashboard-card right-panel-card">
          <div class="card-header">
            <h3>Recent Activity</h3>
          </div>
          <div class="activity-timeline">
            <div v-for="activity in recentActivities" :key="activity.id" class="activity-item">
              <div class="activity-icon-wrapper" :class="activity.type">
                <lucide-icon :name="getActivityIcon(activity.type)" size="14" />
              </div>
              <div class="activity-content">
                <p class="activity-desc">
                  <strong>{{ activity.action }}</strong> {{ activity.target }}
                </p>
                <span class="activity-time">{{ activity.time }}</span>
              </div>
            </div>
          </div>
        </section>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, ref } from "vue";
import { files as api } from "@/api";
import LucideIcon from "@/components/LucideIcon.vue";
import { useAuthStore } from "@/stores/auth";
import { useRouter } from "vue-router";
import * as upload from "@/utils/upload";
import { filesize } from "@/utils";
import dayjs from "dayjs";
import relativeTime from "dayjs/plugin/relativeTime";

dayjs.extend(relativeTime);

const authStore = useAuthStore();
const router = useRouter();

const username = computed(() => {
  if (authStore.user?.username === "admin") {
    return "Jasstej Singh";
  }
  return authStore.user?.username || "User";
});

const greeting = computed(() => {
  const hr = new Date().getHours();
  if (hr < 12) return "Good Morning";
  if (hr < 17) return "Good Afternoon";
  return "Good Evening";
});

const storagePercentage = ref(45);
const isDragging = ref(false);
const fileInput = ref<HTMLInputElement | null>(null);

interface RecentFile {
  name: string;
  isDir: boolean;
  url: string;
  type: string;
  size: number;
  modified: string;
  path: string;
}

const recentFiles = ref<RecentFile[]>([]);

// Simulated shared files list
const sharedWithMe = ref([
  { name: "Project Specs.pdf", type: "pdf", owner: "Sarah Jenkins" },
  { name: "Q3 Assets.zip", type: "zip", owner: "Michael Chen" },
  { name: "Brand Guidelines.docx", type: "doc", owner: "Emma Watson" }
]);

// Simulated recent activity feed
const recentActivities = ref([
  { id: 1, type: "upload", action: "Uploaded", target: "report.pdf", time: "2 minutes ago" },
  { id: 2, type: "delete", action: "Deleted", target: "photo.jpg", time: "1 hour ago" },
  { id: 3, type: "share", action: "Shared", target: "CEH Notes", time: "Yesterday" },
  { id: 4, type: "backup", action: "Backup completed", target: "System logs", time: "2 days ago" }
]);

onMounted(async () => {
  try {
    const res = await api.fetch("/files/");
    if (res && res.items) {
      // Sort files by modified date descending and take top 5
      recentFiles.value = res.items
        .filter((i: any) => !i.isDir)
        .sort((a: any, b: any) => new Date(b.modified).getTime() - new Date(a.modified).getTime())
        .slice(0, 5) as RecentFile[];
    }
  } catch (error) {
    console.error("Error loading files for dashboard:", error);
  }
});

const getFileIcon = (file: any) => {
  const ext = file.name.split(".").pop()?.toLowerCase();
  if (ext === "pdf") return "pdf";
  if (["xls", "xlsx", "csv"].includes(ext || "")) return "excel";
  if (["doc", "docx"].includes(ext || "")) return "file-text";
  if (["png", "jpg", "jpeg", "gif", "webp"].includes(ext || "")) return "image";
  if (["mp4", "mkv", "avi", "mov"].includes(ext || "")) return "video";
  return "file";
};

const getFileClass = (file: any) => {
  const ext = file.name.split(".").pop()?.toLowerCase();
  if (ext === "pdf") return "pdf-theme";
  if (["xls", "xlsx", "csv"].includes(ext || "")) return "excel-theme";
  if (["doc", "docx"].includes(ext || "")) return "doc-theme";
  if (["png", "jpg", "jpeg", "gif", "webp"].includes(ext || "")) return "image-theme";
  return "default-theme";
};

const getActivityIcon = (type: string) => {
  if (type === "upload") return "upload";
  if (type === "delete") return "trash";
  if (type === "share") return "share-2";
  return "check-circle";
};

const formatSize = (bytes: number) => filesize(bytes);
const formatTime = (time: string) => dayjs(time).fromNow();

const openFile = (file: RecentFile) => {
  router.push({ path: file.url });
};

const downloadFile = (file: RecentFile) => {
  api.download(null, file.url);
};

const triggerUpload = () => {
  openFileSelector();
};

const openFileSelector = () => {
  fileInput.value?.click();
};

const handleFileSelect = (event: Event) => {
  const filesList = (event.target as HTMLInputElement).files;
  if (!filesList) return;
  uploadFiles(filesList);
};

const onDragOver = () => {
  isDragging.value = true;
};

const onDragLeave = () => {
  isDragging.value = false;
};

const onDrop = (event: DragEvent) => {
  isDragging.value = false;
  const filesList = event.dataTransfer?.files;
  if (filesList) {
    uploadFiles(filesList);
  }
};

const uploadFiles = (filesList: FileList) => {
  const uploadList: UploadList = [];
  for (let i = 0; i < filesList.length; i++) {
    const file = filesList[i];
    uploadList.push({
      file,
      name: file.name,
      size: file.size,
      isDir: false,
    });
  }
  upload.handleFiles(uploadList, "/files/");
};
</script>

<style scoped>
.dashboard-container {
  padding: 1.5rem;
  max-width: 1400px;
  margin: 0 auto;
  animation: fadeIn var(--transition-normal);
}

.dashboard-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 2rem;
}

.dashboard-header h1 {
  font-size: 2.2rem;
  font-weight: 700;
  margin: 0 0 0.4rem 0;
  color: var(--textSecondary);
}

.dashboard-header .subtitle {
  color: var(--textPrimary);
  margin: 0;
  font-size: 1rem;
}

.btn {
  display: flex;
  align-items: center;
  gap: 0.6rem;
  padding: 0.75rem 1.5rem;
  border-radius: var(--radius-md);
  font-weight: 600;
  font-size: 0.95rem;
  cursor: pointer;
  transition: all var(--transition-fast);
  border: none;
}

.btn-primary {
  background: var(--blue);
  color: white;
  box-shadow: 0 4px 14px rgba(99, 102, 241, 0.4);
}

.btn-primary:hover {
  background: var(--dark-blue);
  transform: translateY(-2px);
}

/* Stats Row */
.stats-grid {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(200px, 1fr));
  gap: 1.2rem;
  margin-bottom: 2rem;
}

.stat-card {
  background: var(--surfacePrimary);
  border: 1px solid var(--borderPrimary);
  border-radius: var(--radius-md);
  padding: 1.2rem;
  display: flex;
  align-items: center;
  gap: 1rem;
  box-shadow: var(--shadow-sm);
  transition: transform var(--transition-fast);
}

.stat-card:hover {
  transform: translateY(-4px);
  box-shadow: var(--shadow-md);
}

.stat-icon {
  width: 48px;
  height: 48px;
  border-radius: var(--radius-sm);
  display: flex;
  align-items: center;
  justify-content: center;
}

.stat-icon.folders { background: rgba(99, 102, 241, 0.1); color: var(--blue); }
.stat-icon.files { background: rgba(16, 185, 129, 0.1); color: var(--icon-green); }
.stat-icon.storage { background: rgba(249, 115, 22, 0.1); color: var(--icon-orange); }
.stat-icon.shared { background: rgba(139, 92, 246, 0.1); color: var(--icon-violet); }
.stat-icon.uploads { background: rgba(239, 68, 68, 0.1); color: var(--icon-red); }

.stat-details {
  display: flex;
  flex-direction: column;
}

.stat-label {
  font-size: 0.85rem;
  color: var(--textPrimary);
}

.stat-value {
  font-size: 1.3rem;
  font-weight: 700;
  color: var(--textSecondary);
}

/* Main Layout Grid */
.dashboard-main-layout {
  display: grid;
  grid-template-columns: 2fr 1fr;
  gap: 1.5rem;
}

@media (max-width: 1024px) {
  .dashboard-main-layout {
    grid-template-columns: 1fr;
  }
}

.layout-left, .layout-right {
  display: flex;
  flex-direction: column;
  gap: 1.5rem;
}

.dashboard-card {
  background: var(--surfacePrimary);
  border: 1px solid var(--borderPrimary);
  border-radius: var(--radius-lg);
  padding: 1.5rem;
  box-shadow: var(--shadow-md);
}

.card-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 1.2rem;
}

.card-header h3 {
  margin: 0;
  font-size: 1.2rem;
  font-weight: 700;
  color: var(--textSecondary);
}

.see-all {
  font-size: 0.9rem;
  font-weight: 600;
  color: var(--blue);
}

/* Storage Bar */
.storage-progress-bar {
  background: var(--surfaceSecondary);
  height: 14px;
  border-radius: 7px;
  overflow: hidden;
  margin-bottom: 1rem;
}

.progress-fill {
  background: linear-gradient(90deg, var(--blue), var(--accent));
  height: 100%;
  border-radius: 7px;
  transition: width 0.8s ease;
}

.storage-legend {
  display: flex;
  justify-content: space-between;
  font-size: 0.9rem;
  color: var(--textPrimary);
}

.storage-legend span strong {
  color: var(--textSecondary);
}

.percentage-badge {
  background: var(--hover);
  color: var(--blue);
  padding: 0.3rem 0.6rem;
  border-radius: var(--radius-sm);
  font-size: 0.85rem;
  font-weight: 700;
}

/* Upload Dropzone */
.upload-dropzone {
  border: 2px dashed var(--borderSecondary);
  cursor: pointer;
  transition: all var(--transition-normal);
  text-align: center;
}

.upload-dropzone:hover, .upload-dropzone.dragging {
  border-color: var(--blue);
  background: var(--hover);
}

.upload-icon-circle {
  width: 60px;
  height: 60px;
  border-radius: 50%;
  background: var(--surfaceSecondary);
  display: flex;
  align-items: center;
  justify-content: center;
  margin: 0 auto 1rem auto;
  color: var(--blue);
  transition: transform var(--transition-fast);
}

.upload-dropzone:hover .upload-icon-circle {
  transform: translateY(-4px);
}

.upload-dropzone h3 {
  margin: 0 0 0.3rem 0;
  color: var(--textSecondary);
  font-size: 1.1rem;
}

.upload-dropzone p {
  margin: 0;
  color: var(--textPrimary);
  font-size: 0.9rem;
}

/* Recent Files List */
.recent-files-list {
  display: flex;
  flex-direction: column;
  gap: 0.8rem;
}

.recent-file-item {
  display: flex;
  align-items: center;
  padding: 0.75rem 1rem;
  border-radius: var(--radius-md);
  border: 1px solid transparent;
  transition: all var(--transition-fast);
  cursor: pointer;
}

.recent-file-item:hover {
  background: var(--surfaceSecondary);
  border-color: var(--borderPrimary);
}

.file-icon-box {
  width: 40px;
  height: 40px;
  border-radius: var(--radius-sm);
  display: flex;
  align-items: center;
  justify-content: center;
  margin-right: 1rem;
}

.pdf-theme { background: rgba(239, 68, 68, 0.1); color: var(--icon-red); }
.excel-theme { background: rgba(16, 185, 129, 0.1); color: var(--icon-green); }
.doc-theme { background: rgba(59, 130, 246, 0.1); color: var(--blue); }
.image-theme { background: rgba(249, 115, 22, 0.1); color: var(--icon-orange); }
.default-theme { background: var(--surfaceSecondary); color: var(--textPrimary); }

.file-details {
  flex-grow: 1;
}

.file-name {
  margin: 0 0 0.2rem 0;
  font-weight: 600;
  font-size: 0.95rem;
  color: var(--textSecondary);
}

.file-meta {
  margin: 0;
  font-size: 0.8rem;
  color: var(--textPrimary);
  display: flex;
  align-items: center;
}

.dot {
  margin: 0 0.4rem;
}

.btn-icon {
  background: transparent;
  border: none;
  color: var(--textPrimary);
  cursor: pointer;
  padding: 0.4rem;
  border-radius: 50%;
  transition: background var(--transition-fast);
}

.btn-icon:hover {
  background: var(--hover);
  color: var(--blue);
}

/* Simple list for Shared with me */
.simple-list {
  display: flex;
  flex-direction: column;
  gap: 0.8rem;
}

.simple-item {
  display: flex;
  align-items: center;
  gap: 0.8rem;
  padding: 0.6rem 0;
  border-bottom: 1px solid var(--divider);
}

.simple-item:last-child {
  border-bottom: none;
}

.simple-icon-box {
  width: 36px;
  height: 36px;
  border-radius: var(--radius-sm);
  display: flex;
  align-items: center;
  justify-content: center;
}

.simple-icon-box.shared {
  background: var(--surfaceSecondary);
  color: var(--blue);
}

.simple-info {
  display: flex;
  flex-direction: column;
}

.item-name {
  margin: 0;
  font-size: 0.9rem;
  font-weight: 600;
  color: var(--textSecondary);
}

.item-owner {
  margin: 0;
  font-size: 0.75rem;
  color: var(--textPrimary);
}

/* Activity Timeline */
.activity-timeline {
  display: flex;
  flex-direction: column;
  gap: 1.2rem;
  position: relative;
  padding-left: 1.5rem;
}

.activity-timeline::before {
  content: "";
  position: absolute;
  left: 6px;
  top: 8px;
  bottom: 8px;
  width: 2px;
  background: var(--divider);
}

.activity-item {
  display: flex;
  gap: 1rem;
  position: relative;
}

.activity-icon-wrapper {
  position: absolute;
  left: -20px;
  top: 2px;
  width: 14px;
  height: 14px;
  border-radius: 50%;
  background: var(--surfacePrimary);
  border: 2px solid var(--divider);
  display: flex;
  align-items: center;
  justify-content: center;
  box-sizing: border-box;
}

.activity-icon-wrapper.upload { border-color: var(--icon-green); color: var(--icon-green); }
.activity-icon-wrapper.delete { border-color: var(--icon-red); color: var(--icon-red); }
.activity-icon-wrapper.share { border-color: var(--icon-violet); color: var(--icon-violet); }
.activity-icon-wrapper.backup { border-color: var(--blue); color: var(--blue); }

.activity-content {
  display: flex;
  flex-direction: column;
}

.activity-desc {
  margin: 0 0 0.2rem 0;
  font-size: 0.85rem;
  color: var(--textSecondary);
}

.activity-time {
  font-size: 0.75rem;
  color: var(--textPrimary);
}

.empty-state {
  text-align: center;
  padding: 2rem 0;
  color: var(--textPrimary);
}

.empty-icon {
  margin-bottom: 0.5rem;
  opacity: 0.5;
}
</style>
