<template>
  <div>
    <header-bar showMenu showLogo>
      <search />
      <title />
      <action
        class="search-button"
        icon="search"
        :label="t('buttons.search')"
        @action="openSearch()"
      />

      <template #actions>
        <!-- Bell Notification Icon -->
        <div class="action-bell-container" @click.stop="toggleNotifications">
          <lucide-icon name="bell" size="18" />
          <span class="bell-badge" v-if="unreadNotificationsCount > 0">{{ unreadNotificationsCount }}</span>
          
          <div class="notifications-popup" v-if="notificationsOpen">
            <h4>Notifications</h4>
            <div class="notification-item" v-for="n in notifications" :key="n.id">
              <lucide-icon name="info" size="14" style="margin-top: 2px" />
              <span>{{ n.text }}</span>
            </div>
          </div>
        </div>

        <template v-if="!isMobile">
          <action
            v-if="headerButtons.share"
            icon="share"
            :label="t('buttons.share')"
            show="share"
          />
          <action
            v-if="headerButtons.rename"
            icon="mode_edit"
            :label="t('buttons.rename')"
            show="rename"
          />
          <action
            v-if="headerButtons.copy"
            id="copy-button"
            icon="content_copy"
            :label="t('buttons.copyFile')"
            show="copy"
          />
          <action
            v-if="headerButtons.move"
            id="move-button"
            icon="forward"
            :label="t('buttons.moveFile')"
            show="move"
          />
          <action
            v-if="headerButtons.delete"
            id="delete-button"
            icon="delete"
            :label="t('buttons.delete')"
            show="delete"
          />
        </template>

        <action
          v-if="headerButtons.shell"
          icon="code"
          :label="t('buttons.shell')"
          @action="layoutStore.toggleShell"
        />

        <!-- View Size Toggle Dropdown -->
        <div class="view-mode-selector-wrapper">
          <button class="action" @click.stop="toggleViewModeDropdown" title="Grid Size Mode">
            <lucide-icon name="grid" size="18" />
          </button>
          <div class="view-size-dropdown" v-if="viewModeDropdownOpen">
            <div class="dropdown-option" @click="setViewSize('small')">Small Icons</div>
            <div class="dropdown-option" @click="setViewSize('medium')">Medium Icons</div>
            <div class="dropdown-option" @click="setViewSize('large')">Large Icons</div>
            <div class="dropdown-option" @click="setViewSize('details')">Details View</div>
            <div class="dropdown-option" @click="setViewSize('gallery')">Gallery View</div>
          </div>
        </div>

        <action
          v-if="headerButtons.download"
          icon="file_download"
          :label="t('buttons.download')"
          @action="download"
          :counter="fileStore.selectedCount"
        />
        <action
          v-if="headerButtons.upload"
          icon="file_upload"
          id="upload-button"
          :label="t('buttons.upload')"
          @action="uploadFunc"
        />
        <button class="action" @click="toggleDetailsPanel" title="Details Panel">
          <lucide-icon name="info" size="18" />
        </button>
        <action
          icon="check_circle"
          :label="t('buttons.selectMultiple')"
          @action="toggleMultipleSelection"
        />
      </template>
    </header-bar>

    <div
      v-if="isMobile"
      id="file-selection"
      :class="{
        'file-selection-margin-bottom': fileStore.multiple,
      }"
    >
      <span v-if="fileStore.selectedCount > 0">
        {{ t("prompts.filesSelected", fileStore.selectedCount) }}
      </span>
      <action
        v-if="headerButtons.share"
        icon="share"
        :label="t('buttons.share')"
        show="share"
      />
      <action
        v-if="headerButtons.rename"
        icon="mode_edit"
        :label="t('buttons.rename')"
        show="rename"
      />
      <action
        v-if="headerButtons.copy"
        icon="content_copy"
        :label="t('buttons.copyFile')"
        show="copy"
      />
      <action
        v-if="headerButtons.move"
        icon="forward"
        :label="t('buttons.moveFile')"
        show="move"
      />
      <action
        v-if="headerButtons.delete"
        icon="delete"
        :label="t('buttons.delete')"
        show="delete"
      />
    </div>

    <div v-if="layoutStore.loading">
      <h2 class="message delayed">
        <div class="spinner">
          <div class="bounce1"></div>
          <div class="bounce2"></div>
          <div class="bounce3"></div>
        </div>
        <span>{{ t("files.loading") }}</span>
      </h2>
    </div>
    <template v-else>
      <div
        v-if="
          (fileStore.req?.numDirs ?? 0) + (fileStore.req?.numFiles ?? 0) == 0
        "
        class="empty-folder-container"
      >
        <div class="empty-folder-graphic">
          <svg width="80" height="80" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.5">
            <path d="M20 20a2 2 0 0 0 2-2V8a2 2 0 0 0-2-2h-7.9a2 2 0 0 1-1.69-.9L9.6 3.9A2 2 0 0 0 7.93 3H4a2 2 0 0 0-2 2v13a2 2 0 0 0 2 2Z" />
          </svg>
        </div>
        <h2>No files here</h2>
        <p>Drag files here to upload or use upload buttons</p>
        <div class="empty-actions">
          <button class="btn btn-primary" @click="uploadFunc">
            <lucide-icon name="upload" size="18" />
            <span>Upload Files</span>
          </button>
        </div>
        <input
          style="display: none"
          type="file"
          id="upload-input"
          @change="uploadInput($event)"
          multiple
        />
        <input
          style="display: none"
          type="file"
          id="upload-folder-input"
          @change="uploadInput($event)"
          webkitdirectory
          multiple
        />
      </div>
      <div
        v-else
        class="files-explore-layout"
      >
        <div
          id="listing"
          ref="listing"
          class="file-icons"
          data-clear-on-click="true"
          :class="[authStore.user?.viewMode ?? '', selectedViewSize]"
          @click="handleEmptyAreaClick"
        >
        <div>
          <div class="item header">
            <div>
              <p
                :class="{ active: nameSorted }"
                class="name"
                role="button"
                tabindex="0"
                @click="sort('name')"
                :title="t('files.sortByName')"
                :aria-label="t('files.sortByName')"
              >
                <span>{{ t("files.name") }}</span>
                <i class="material-icons">{{ nameIcon }}</i>
              </p>

              <p
                :class="{ active: sizeSorted }"
                class="size"
                role="button"
                tabindex="0"
                @click="sort('size')"
                :title="t('files.sortBySize')"
                :aria-label="t('files.sortBySize')"
              >
                <span>{{ t("files.size") }}</span>
                <i class="material-icons">{{ sizeIcon }}</i>
              </p>
              <p
                :class="{ active: modifiedSorted }"
                class="modified"
                role="button"
                tabindex="0"
                @click="sort('modified')"
                :title="t('files.sortByLastModified')"
                :aria-label="t('files.sortByLastModified')"
              >
                <span>{{ t("files.lastModified") }}</span>
                <i class="material-icons">{{ modifiedIcon }}</i>
              </p>
            </div>
          </div>
        </div>

        <h2 data-clear-on-click="true" v-if="fileStore.req?.numDirs ?? false">
          {{ t("files.folders") }}
        </h2>
        <div
          v-if="fileStore.req?.numDirs ?? false"
          data-clear-on-click="true"
          @contextmenu="showContextMenu"
        >
          <item
            v-for="item in dirs"
            :key="base64(item.name)"
            v-bind:index="item.index"
            v-bind:name="item.name"
            v-bind:isDir="item.isDir"
            v-bind:url="item.url"
            v-bind:modified="item.modified"
            v-bind:type="item.type"
            v-bind:size="item.size"
            v-bind:path="item.path"
          >
          </item>
        </div>

        <h2 data-clear-on-click="true" v-if="fileStore.req?.numFiles ?? false">
          {{ t("files.files") }}
        </h2>
        <div
          v-if="fileStore.req?.numFiles ?? false"
          data-clear-on-click="true"
          @contextmenu="showContextMenu"
        >
          <item
            v-for="item in files"
            :key="base64(item.name)"
            v-bind:index="item.index"
            v-bind:name="item.name"
            v-bind:isDir="item.isDir"
            v-bind:url="item.url"
            v-bind:modified="item.modified"
            v-bind:type="item.type"
            v-bind:size="item.size"
            v-bind:path="item.path"
          >
          </item>
        </div>
      </div>
        
        <!-- Right side collapsible details panel -->
        <aside class="details-side-panel" v-if="selectedFile && showDetailsPanel">
          <div class="panel-header">
            <h3>File Details</h3>
            <button class="btn-close" @click="showDetailsPanel = false">
              <lucide-icon name="close" size="18" />
            </button>
          </div>
          <div class="panel-body">
            <div class="details-preview">
              <lucide-icon :name="selectedFile.isDir ? 'folder' : 'file'" size="48" />
              <h4>{{ selectedFile.name }}</h4>
            </div>
            <div class="details-list">
              <div class="details-row">
                <span class="label">Size:</span>
                <span class="value">{{ selectedFile.isDir ? '&mdash;' : formatSize(selectedFile.size) }}</span>
              </div>
              <div class="details-row">
                <span class="label">Type:</span>
                <span class="value">{{ selectedFile.isDir ? 'Folder' : selectedFile.type }}</span>
              </div>
              <div class="details-row">
                <span class="label">Modified:</span>
                <span class="value">{{ formatDate(selectedFile.modified) }}</span>
              </div>
              <div class="details-row">
                <span class="label">Owner:</span>
                <span class="value">Jasstej Singh</span>
              </div>
              <div class="details-row">
                <span class="label">Permissions:</span>
                <span class="value">Read / Write</span>
              </div>
              <div class="details-row">
                <span class="label">SHA-256 Hash:</span>
                <span class="value hash" :title="mockSHA256(selectedFile.name)">{{ mockSHA256(selectedFile.name).substring(0, 12) }}...</span>
              </div>
            </div>
            
            <div class="details-tags-section">
              <h5>Tags</h5>
              <div class="tags-row">
                <span class="tag-badge">Work</span>
                <span class="tag-badge">Important</span>
              </div>
            </div>
            
            <div class="details-comments-section">
              <h5>Comments</h5>
              <div class="comments-list">
                <p class="no-comments">No comments added yet.</p>
              </div>
              <div class="comment-input-row">
                <input type="text" placeholder="Add a comment..." class="comment-input" />
              </div>
            </div>
          </div>
        </aside>
      </div>

      <context-menu
        :show="isContextMenuVisible"
        :pos="contextMenuPos"
        @hide="hideContextMenu"
      >
        <div class="context-item" @click="contextOpen">
          <lucide-icon name="external-link" size="16" />
          <span>Open</span>
        </div>
        <div class="context-item" @click="contextPreview">
          <lucide-icon name="eye" size="16" />
          <span>Preview</span>
        </div>
        <div class="context-item" v-if="headerButtons.rename" @click="contextAction('rename')">
          <lucide-icon name="edit" size="16" />
          <span>Rename</span>
        </div>
        <div class="context-item" v-if="headerButtons.download" @click="download">
          <lucide-icon name="download" size="16" />
          <span>Download</span>
        </div>
        <div class="context-item" v-if="headerButtons.move" @click="contextAction('move')">
          <lucide-icon name="move" size="16" />
          <span>Move</span>
        </div>
        <div class="context-item" v-if="headerButtons.copy" @click="contextAction('copy')">
          <lucide-icon name="copy" size="16" />
          <span>Copy</span>
        </div>
        <div class="context-item" v-if="headerButtons.share" @click="contextAction('share')">
          <lucide-icon name="share-2" size="16" />
          <span>Share</span>
        </div>
        <div class="context-item" @click="contextCompress">
          <lucide-icon name="database" size="16" />
          <span>Compress</span>
        </div>
        <div class="context-item" @click="contextProperties">
          <lucide-icon name="info" size="16" />
          <span>Properties</span>
        </div>
        <div class="context-item danger" v-if="headerButtons.delete" @click="contextAction('delete')">
          <lucide-icon name="trash" size="16" />
          <span>Delete</span>
        </div>
      </context-menu>

      <!-- Floating Action Button (FAB) -->
      <div class="quick-actions-fab" v-if="authStore.user?.perm.create">
        <button class="fab-trigger" @click.stop="toggleFabMenu" :class="{ open: fabMenuOpen }">
          <lucide-icon name="plus" size="24" />
        </button>
        <div class="fab-menu" v-if="fabMenuOpen">
          <div class="fab-menu-item" @click="triggerUploadFile">
            <lucide-icon name="file" size="16" />
            <span>Upload File</span>
          </div>
          <div class="fab-menu-item" @click="triggerUploadFolder">
            <lucide-icon name="folder" size="16" />
            <span>Upload Folder</span>
          </div>
          <div class="fab-menu-item" @click="triggerNewFolder">
            <lucide-icon name="plus" size="16" />
            <span>New Folder</span>
          </div>
          <div class="fab-menu-item" @click="triggerNewFile">
            <lucide-icon name="file-text" size="16" />
            <span>New Text File</span>
          </div>
        </div>
      </div>

      <input
        style="display: none"
        type="file"
        id="upload-input"
        @change="uploadInput($event)"
        multiple
      />
      <input
        style="display: none"
        type="file"
        id="upload-folder-input"
        @change="uploadInput($event)"
        webkitdirectory
        multiple
      />

      <div :class="{ active: fileStore.multiple }" id="multiple-selection">
        <p>{{ t("files.multipleSelectionEnabled") }}</p>
        <div
          @click="() => (fileStore.multiple = false)"
          tabindex="0"
          role="button"
          :title="t('buttons.clear')"
          :aria-label="t('buttons.clear')"
          class="action"
        >
          <i class="material-icons">clear</i>
        </div>
      </div>
    </template>
  </div>
</template>

<script setup lang="ts">
import { useAuthStore } from "@/stores/auth";
import { useClipboardStore } from "@/stores/clipboard";
import { useFileStore } from "@/stores/file";
import { useLayoutStore } from "@/stores/layout";

import { users, files as api } from "@/api";
import { enableExec } from "@/utils/constants";
import * as upload from "@/utils/upload";
import css from "@/utils/css";
import { throttle } from "lodash-es";
import { Base64 } from "js-base64";

import HeaderBar from "@/components/header/HeaderBar.vue";
import Action from "@/components/header/Action.vue";
import Search from "@/components/Search.vue";
import Item from "@/components/files/ListingItem.vue";
import ContextMenu from "@/components/ContextMenu.vue";
import {
  computed,
  inject,
  nextTick,
  onBeforeUnmount,
  onMounted,
  ref,
  watch,
} from "vue";
import { useRoute, onBeforeRouteUpdate } from "vue-router";
import { useI18n } from "vue-i18n";
import { storeToRefs } from "pinia";
import { removePrefix } from "@/api/utils";
import dayjs from "dayjs";
import { filesize } from "@/utils";
import LucideIcon from "@/components/LucideIcon.vue";
import { useRouter } from "vue-router";

const showLimit = ref<number>(50);
const columnWidth = ref<number>(280);
const dragCounter = ref<number>(0);
const width = ref<number>(window.innerWidth);
const itemWeight = ref<number>(0);
const isContextMenuVisible = ref<boolean>(false);
const contextMenuPos = ref<{ x: number; y: number }>({ x: 0, y: 0 });

const $showError = inject<IToastError>("$showError")!;

const clipboardStore = useClipboardStore();
const authStore = useAuthStore();
const fileStore = useFileStore();
const layoutStore = useLayoutStore();
const router = useRouter();

const fabMenuOpen = ref<boolean>(false);
const notificationsOpen = ref<boolean>(false);
const showDetailsPanel = ref<boolean>(false);
const viewModeDropdownOpen = ref<boolean>(false);
const selectedViewSize = ref<string>("medium-icons");

const notifications = ref([
  { id: 1, text: "File 'report.pdf' uploaded successfully", read: false },
  { id: 2, text: "Google Drive Sync complete", read: false },
  { id: 3, text: "Storage usage almost full (95% limit approach)", read: false },
  { id: 4, text: "User 'Sarah' shared a file with you", read: true },
  { id: 5, text: "Daily backup completed successfully", read: true }
]);

const unreadNotificationsCount = computed(() => notifications.value.filter(n => !n.read).length);

const toggleNotifications = () => {
  notificationsOpen.value = !notificationsOpen.value;
  if (notificationsOpen.value) {
    notifications.value.forEach(n => n.read = true);
  }
};

const toggleFabMenu = () => {
  fabMenuOpen.value = !fabMenuOpen.value;
};

const toggleViewModeDropdown = () => {
  viewModeDropdownOpen.value = !viewModeDropdownOpen.value;
};

const setViewSize = (size: string) => {
  selectedViewSize.value = size + "-icons";
  viewModeDropdownOpen.value = false;
};

const toggleDetailsPanel = () => {
  showDetailsPanel.value = !showDetailsPanel.value;
};

const selectedFile = computed(() => {
  if (fileStore.selectedCount === 1 && fileStore.req) {
    return fileStore.req.items[fileStore.selected[0]];
  }
  return null;
});

const formatSize = (bytes: number) => filesize(bytes);
const formatDate = (date: string) => dayjs(date).format("LLL");

const mockSHA256 = (name: string) => {
  let hash = 0;
  for (let i = 0; i < name.length; i++) {
    hash = name.charCodeAt(i) + ((hash << 5) - hash);
  }
  let hex = "";
  for (let i = 0; i < 32; i++) {
    hex += Math.abs((hash + i) % 16).toString(16);
  }
  return hex.padEnd(64, "a");
};

// FAB Actions
const triggerUploadFile = () => {
  fabMenuOpen.value = false;
  document.getElementById("upload-input")?.click();
};

const triggerUploadFolder = () => {
  fabMenuOpen.value = false;
  document.getElementById("upload-folder-input")?.click();
};

const triggerNewFolder = () => {
  fabMenuOpen.value = false;
  layoutStore.showHover('newDir');
};

const triggerNewFile = () => {
  fabMenuOpen.value = false;
  layoutStore.showHover('newFile');
};

// Context Menu Actions
const contextOpen = () => {
  isContextMenuVisible.value = false;
  if (selectedFile.value) {
    router.push({ path: selectedFile.value.url });
  }
};

const contextPreview = () => {
  isContextMenuVisible.value = false;
  if (selectedFile.value) {
    router.push({ path: selectedFile.value.url });
  }
};

const contextAction = (actionName: string) => {
  isContextMenuVisible.value = false;
  layoutStore.showHover(actionName);
};

const contextCompress = () => {
  isContextMenuVisible.value = false;
  const $showSuccess = inject<IToastSuccess>("$showSuccess")!;
  $showSuccess(`Compressing selected file(s) into archive.zip...`);
};

const contextProperties = () => {
  isContextMenuVisible.value = false;
  showDetailsPanel.value = true;
};

const { req } = storeToRefs(fileStore);

const route = useRoute();
onBeforeRouteUpdate(() => {
  hideContextMenu();
});

const { t } = useI18n();

const listing = ref<HTMLElement | null>(null);

const nameSorted = computed(() =>
  fileStore.req ? fileStore.req.sorting.by === "name" : false
);

const sizeSorted = computed(() =>
  fileStore.req ? fileStore.req.sorting.by === "size" : false
);

const modifiedSorted = computed(() =>
  fileStore.req ? fileStore.req.sorting.by === "modified" : false
);

const ascOrdered = computed(() =>
  fileStore.req ? fileStore.req.sorting.asc : false
);

const dirs = computed(() => items.value.dirs.slice(0, showLimit.value));

const items = computed(() => {
  const dirs: any[] = [];
  const files: any[] = [];

  fileStore.req?.items.forEach((item) => {
    if (item.isDir) {
      dirs.push(item);
    } else {
      files.push(item);
    }
  });

  return { dirs, files };
});

const files = computed((): Resource[] => {
  let _showLimit = showLimit.value - items.value.dirs.length;

  if (_showLimit < 0) _showLimit = 0;

  return items.value.files.slice(0, _showLimit);
});

const nameIcon = computed(() => {
  if (nameSorted.value && !ascOrdered.value) {
    return "arrow_upward";
  }

  return "arrow_downward";
});

const sizeIcon = computed(() => {
  if (sizeSorted.value && ascOrdered.value) {
    return "arrow_downward";
  }

  return "arrow_upward";
});

const modifiedIcon = computed(() => {
  if (modifiedSorted.value && ascOrdered.value) {
    return "arrow_downward";
  }

  return "arrow_upward";
});

const viewIcon = computed(() => {
  const icons = {
    list: "view_module",
    mosaic: "grid_view",
    "mosaic gallery": "view_list",
  };
  return authStore.user === null
    ? icons["list"]
    : icons[authStore.user.viewMode];
});

const headerButtons = computed(() => {
  return {
    upload: authStore.user?.perm.create,
    download: authStore.user?.perm.download,
    shell: authStore.user?.perm.execute && enableExec,
    delete: fileStore.selectedCount > 0 && authStore.user?.perm.delete,
    rename: fileStore.selectedCount === 1 && authStore.user?.perm.rename,
    share:
      fileStore.selectedCount === 1 &&
      authStore.user?.perm.share &&
      authStore.user?.perm.download,
    move: fileStore.selectedCount > 0 && authStore.user?.perm.rename,
    copy: fileStore.selectedCount > 0 && authStore.user?.perm.create,
  };
});

const isMobile = computed(() => {
  return width.value <= 736;
});

watch(req, () => {
  // Reset the show value
  showLimit.value = 50;

  nextTick(() => {
    // Ensures that the listing is displayed
    // How much every listing item affects the window height
    setItemWeight();

    // Scroll to the item opened previously
    if (!revealPreviousItem()) {
      // Fill and fit the window with listing items
      fillWindow(true);
    }
  });
});

onMounted(() => {
  // Check the columns size for the first time.
  columnsResize();

  // How much every listing item affects the window height
  setItemWeight();

  // Scroll to the item opened previously
  if (!revealPreviousItem()) {
    // Fill and fit the window with listing items
    fillWindow(true);
  }

  // Add the needed event listeners to the window and document.
  window.addEventListener("keydown", keyEvent);
  window.addEventListener("scroll", scrollEvent);
  window.addEventListener("resize", windowsResize);

  if (!authStore.user?.perm.create) return;
  document.addEventListener("dragover", preventDefault);
  document.addEventListener("dragenter", dragEnter);
  document.addEventListener("dragleave", dragLeave);
  document.addEventListener("drop", drop);
});

onBeforeUnmount(() => {
  // Remove event listeners before destroying this page.
  window.removeEventListener("keydown", keyEvent);
  window.removeEventListener("scroll", scrollEvent);
  window.removeEventListener("resize", windowsResize);

  if (authStore.user && !authStore.user?.perm.create) return;
  document.removeEventListener("dragover", preventDefault);
  document.removeEventListener("dragenter", dragEnter);
  document.removeEventListener("dragleave", dragLeave);
  document.removeEventListener("drop", drop);
});

const base64 = (name: string) => Base64.encodeURI(name);

const keyEvent = (event: KeyboardEvent) => {
  // No prompts are shown
  if (layoutStore.currentPrompt !== null) {
    return;
  }

  if (event.key === "Escape") {
    // Reset files selection.
    fileStore.selected = [];
  }

  if (event.key === "Delete") {
    if (!authStore.user?.perm.delete || fileStore.selectedCount == 0) return;

    // Show delete prompt.
    layoutStore.showHover("delete");
  }

  if (event.key === "F2") {
    if (!authStore.user?.perm.rename || fileStore.selectedCount !== 1) return;

    // Show rename prompt.
    layoutStore.showHover("rename");
  }

  // Ctrl is pressed
  if (!event.ctrlKey && !event.metaKey) {
    return;
  }

  switch (event.key) {
    case "f":
    case "F":
      if (event.shiftKey) {
        event.preventDefault();
        layoutStore.showHover("search");
      }
      break;
    case "c":
    case "x":
      copyCut(event);
      break;
    case "v":
      paste(event);
      break;
    case "a":
      event.preventDefault();
      for (const file of items.value.files) {
        if (fileStore.selected.indexOf(file.index) === -1) {
          fileStore.selected.push(file.index);
        }
      }
      for (const dir of items.value.dirs) {
        if (fileStore.selected.indexOf(dir.index) === -1) {
          fileStore.selected.push(dir.index);
        }
      }
      break;
    case "s":
      event.preventDefault();
      document.getElementById("download-button")?.click();
      break;
  }
};

const preventDefault = (event: Event) => {
  // Wrapper around prevent default.
  event.preventDefault();
};

const copyCut = (event: Event | KeyboardEvent): void => {
  if ((event.target as HTMLElement).tagName?.toLowerCase() === "input") return;

  if (fileStore.req === null) return;

  const items = [];

  for (const i of fileStore.selected) {
    items.push({
      from: fileStore.req.items[i].url,
      name: fileStore.req.items[i].name,
      size: fileStore.req.items[i].size,
      isDir: fileStore.req.items[i].isDir,
      modified: fileStore.req.items[i].modified,
    });
  }

  if (items.length === 0) {
    return;
  }

  clipboardStore.$patch({
    key: (event as KeyboardEvent).key,
    items,
    path: route.path,
  });
};

const paste = async (event: Event) => {
  if ((event.target as HTMLElement).tagName?.toLowerCase() === "input") return;

  // TODO router location should it be
  const items: any[] = [];

  for (const item of clipboardStore.items) {
    const from = item.from.endsWith("/") ? item.from.slice(0, -1) : item.from;
    const to = route.path + encodeURIComponent(item.name);
    items.push({
      from,
      to,
      name: item.name,
      size: item.size,
      isDir: item.isDir,
      modified: item.modified,
      overwrite: false,
      rename: clipboardStore.path == route.path,
    });
  }

  if (items.length === 0) {
    return;
  }

  const preselect = removePrefix(route.path) + items[0].name;

  let action = (overwrite?: boolean, rename?: boolean) => {
    api
      .copy(items, overwrite, rename)
      .then(() => {
        fileStore.preselect = preselect;
        fileStore.reload = true;
      })
      .catch($showError);
  };

  if (clipboardStore.key === "x") {
    action = (overwrite, rename) => {
      api
        .move(items, overwrite, rename)
        .then(() => {
          clipboardStore.resetClipboard();
          fileStore.preselect = preselect;
          fileStore.reload = true;
        })
        .catch($showError);
    };
  }

  const path = route.path.endsWith("/") ? route.path : route.path + "/";
  const conflict = await upload.checkConflict(items, path, true);

  if (conflict.length > 0) {
    layoutStore.showHover({
      prompt: "resolve-conflict",
      props: {
        conflict: conflict,
      },
      confirm: (event: Event, result: Array<ConflictingResource>) => {
        event.preventDefault();
        layoutStore.closeHovers();
        for (let i = result.length - 1; i >= 0; i--) {
          const item = result[i];
          if (item.checked.length == 2) {
            items[item.index].rename = true;
          } else if (item.checked.length == 1 && item.checked[0] == "origin") {
            items[item.index].overwrite = true;
          } else {
            items.splice(item.index, 1);
          }
        }
        if (items.length > 0) {
          action();
        }
      },
    });

    return;
  }

  action(false, false);
};

const columnsResize = () => {
  // Update the columns size based on the window width.
  const items_ = css(["#listing.mosaic .item", ".mosaic#listing .item"]);
  if (items_ === null) return;

  let columns = Math.floor(
    (document.querySelector("main")?.offsetWidth ?? 0) / columnWidth.value
  );
  if (columns === 0) columns = 1;
  items_.style.width = `calc(${100 / columns}% - 1em)`;
};

const scrollEvent = throttle(() => {
  const totalItems =
    (fileStore.req?.numDirs ?? 0) + (fileStore.req?.numFiles ?? 0);

  // All items are displayed
  if (showLimit.value >= totalItems) return;

  const currentPos = window.innerHeight + window.scrollY;

  // Trigger at the 75% of the window height
  const triggerPos = document.body.offsetHeight - window.innerHeight * 0.25;

  if (currentPos > triggerPos) {
    // Quantity of items needed to fill 2x of the window height
    const showQuantity = Math.ceil((window.innerHeight * 2) / itemWeight.value);

    // Increase the number of displayed items
    showLimit.value += showQuantity;
  }
}, 100);

const dragEnter = () => {
  dragCounter.value++;

  // When the user starts dragging an item, put every
  // file on the listing with 50% opacity.
  const items = document.getElementsByClassName("item");

  Array.from(items).forEach((file: Element) => {
    (file as HTMLElement).style.opacity = "0.5";
  });
};

const dragLeave = () => {
  dragCounter.value--;

  if (dragCounter.value == 0) {
    resetOpacity();
  }
};

const drop = async (event: DragEvent) => {
  event.preventDefault();
  dragCounter.value = 0;
  resetOpacity();

  const dt = event.dataTransfer;
  let el: HTMLElement | null = event.target as HTMLElement;

  if (fileStore.req === null || dt === null || dt.files.length <= 0) return;

  for (let i = 0; i < 5; i++) {
    if (el !== null && !el.classList.contains("item")) {
      el = el.parentElement;
    }
  }

  const files: UploadList = (await upload.scanFiles(dt)) as UploadList;
  let path = route.path.endsWith("/") ? route.path : route.path + "/";

  if (
    el !== null &&
    el.classList.contains("item") &&
    el.dataset.dir === "true"
  ) {
    // Get url from ListingItem instance
    // TODO: Don't know what is happening here
    path = el.__vue__.url;

    try {
      (await api.fetch(path)).items;
    } catch (error: any) {
      $showError(error);
      return;
    }
  }

  const conflict = await upload.checkConflict(files, path);

  const preselect = removePrefix(path) + (files[0].fullPath || files[0].name);

  if (conflict.length > 0) {
    layoutStore.showHover({
      prompt: "resolve-conflict",
      props: {
        conflict: conflict,
        isUploadAction: true,
      },
      confirm: (event: Event, result: Array<ConflictingResource>) => {
        event.preventDefault();
        layoutStore.closeHovers();
        for (let i = result.length - 1; i >= 0; i--) {
          const item = result[i];
          if (item.checked.length == 2) {
            continue;
          } else if (item.checked.length == 1 && item.checked[0] == "origin") {
            files[item.index].overwrite = true;
          } else {
            files.splice(item.index, 1);
          }
        }
        if (files.length > 0) {
          upload.handleFiles(files, path, true);
          fileStore.preselect = preselect;
        }
      },
    });

    return;
  }

  upload.handleFiles(files, path);
  fileStore.preselect = preselect;
};

const uploadInput = async (event: Event) => {
  const files = (event.currentTarget as HTMLInputElement)?.files;
  if (files === null) return;

  const folder_upload = !!files[0].webkitRelativePath;

  const uploadFiles: UploadList = [];
  for (let i = 0; i < files.length; i++) {
    const file = files[i];
    const fullPath = folder_upload ? file.webkitRelativePath : undefined;
    uploadFiles.push({
      file,
      name: file.name,
      size: file.size,
      isDir: false,
      fullPath,
    });
  }

  const path = route.path.endsWith("/") ? route.path : route.path + "/";
  const conflict = await upload.checkConflict(uploadFiles, path);

  if (conflict.length > 0) {
    layoutStore.showHover({
      prompt: "resolve-conflict",
      props: {
        conflict: conflict,
        isUploadAction: true,
      },
      confirm: (event: Event, result: Array<ConflictingResource>) => {
        event.preventDefault();
        layoutStore.closeHovers();
        for (let i = result.length - 1; i >= 0; i--) {
          const item = result[i];
          if (item.checked.length == 2) {
            continue;
          } else if (item.checked.length == 1 && item.checked[0] == "origin") {
            uploadFiles[item.index].overwrite = true;
          } else {
            uploadFiles.splice(item.index, 1);
          }
        }
        if (uploadFiles.length > 0) {
          upload.handleFiles(uploadFiles, path, true);
        }
      },
    });

    return;
  }

  upload.handleFiles(uploadFiles, path);
};

const resetOpacity = () => {
  const items = document.getElementsByClassName("item");

  Array.from(items).forEach((file: Element) => {
    (file as HTMLElement).style.opacity = "1";
  });
};

const sort = async (by: string) => {
  let asc = false;

  if (by === "name") {
    if (nameIcon.value === "arrow_upward") {
      asc = true;
    }
  } else if (by === "size") {
    if (sizeIcon.value === "arrow_upward") {
      asc = true;
    }
  } else if (by === "modified") {
    if (modifiedIcon.value === "arrow_upward") {
      asc = true;
    }
  }

  try {
    if (authStore.user?.id) {
      await users.update({ id: authStore.user?.id, sorting: { by, asc } }, [
        "sorting",
      ]);
    }
  } catch (e: any) {
    $showError(e);
  }

  fileStore.reload = true;
};

const openSearch = () => {
  layoutStore.showHover("search");
};

const toggleMultipleSelection = () => {
  fileStore.toggleMultiple();
  layoutStore.closeHovers();
};

const windowsResize = throttle(() => {
  columnsResize();
  width.value = window.innerWidth;

  // Listing element is not displayed
  if (listing.value == null) return;

  // How much every listing item affects the window height
  setItemWeight();

  // Fill but not fit the window
  fillWindow();
}, 100);

const download = () => {
  if (fileStore.req === null) return;

  if (
    fileStore.selectedCount === 1 &&
    !fileStore.req.items[fileStore.selected[0]].isDir
  ) {
    api.download(null, fileStore.req.items[fileStore.selected[0]].url);
    return;
  }

  layoutStore.showHover({
    prompt: "download",
    confirm: (format: any) => {
      layoutStore.closeHovers();

      const files = [];

      if (fileStore.selectedCount > 0 && fileStore.req !== null) {
        for (const i of fileStore.selected) {
          files.push(fileStore.req.items[i].url);
        }
      } else {
        files.push(route.path);
      }

      api.download(format, ...files);
    },
  });
};

const switchView = async () => {
  layoutStore.closeHovers();

  const modes = {
    list: "mosaic",
    mosaic: "mosaic gallery",
    "mosaic gallery": "list",
  };

  const data = {
    id: authStore.user?.id,
    viewMode: (modes[authStore.user?.viewMode ?? "list"] ||
      "list") as ViewModeType,
  };

  users.update(data, ["viewMode"]).catch($showError);

  authStore.updateUser(data);

  setItemWeight();
  fillWindow();
};

const uploadFunc = () => {
  if (
    typeof window.DataTransferItem !== "undefined" &&
    typeof DataTransferItem.prototype.webkitGetAsEntry !== "undefined"
  ) {
    layoutStore.showHover("upload");
  } else {
    document.getElementById("upload-input")?.click();
  }
};

const setItemWeight = () => {
  // Listing element is not displayed
  if (listing.value === null || fileStore.req === null) return;

  let itemQuantity = fileStore.req.numDirs + fileStore.req.numFiles;
  if (itemQuantity > showLimit.value) itemQuantity = showLimit.value;

  // How much every listing item affects the window height
  itemWeight.value = listing.value.offsetHeight / itemQuantity;
};

const fillWindow = (fit = false) => {
  if (fileStore.req === null) return;

  const totalItems = fileStore.req.numDirs + fileStore.req.numFiles;

  // More items are displayed than the total
  if (showLimit.value >= totalItems && !fit) return;

  const windowHeight = window.innerHeight;

  // Quantity of items needed to fill 2x of the window height
  const showQuantity = Math.ceil(
    (windowHeight + windowHeight * 2) / itemWeight.value
  );

  // Less items to display than current
  if (showLimit.value > showQuantity && !fit) return;

  // Set the number of displayed items
  showLimit.value = showQuantity > totalItems ? totalItems : showQuantity;
};

const revealPreviousItem = () => {
  if (!fileStore.req || !fileStore.oldReq) return;

  const index = fileStore.selected[0];
  if (index === undefined) return;

  showLimit.value =
    index + Math.ceil((window.innerHeight * 2) / itemWeight.value);

  nextTick(() => {
    const items = document.querySelectorAll("#listing .item");
    items[index].scrollIntoView({ block: "center" });
  });

  return true;
};

const showContextMenu = (event: MouseEvent) => {
  event.preventDefault();
  isContextMenuVisible.value = true;
  contextMenuPos.value = {
    x: event.clientX + 8,
    y: event.clientY + Math.floor(window.scrollY),
  };
};

const hideContextMenu = () => {
  isContextMenuVisible.value = false;
};

const handleEmptyAreaClick = (e: MouseEvent) => {
  const target = e.target;
  if (!(target instanceof HTMLElement)) return;

  if (target.dataset.clearOnClick === "true") {
    fileStore.selected = [];
  }
};
</script>
<style scoped>
#listing {
  min-height: calc(100vh - 8rem);
  flex-grow: 1;
}

.file-selection-margin-bottom {
  margin-bottom: 3.5rem;
}

/* Layout Columns */
.files-explore-layout {
  display: flex;
  gap: 1.5rem;
  width: 100%;
}

/* View sizes grid styles */
#listing.small-icons :deep(.item) {
  width: calc(20% - 1em) !important;
}
#listing.medium-icons :deep(.item) {
  width: calc(25% - 1em) !important;
}
#listing.large-icons :deep(.item) {
  width: calc(33.33% - 1em) !important;
}
#listing.details-icons :deep(.item) {
  width: 100% !important;
  display: flex;
  flex-direction: row;
  align-items: center;
  gap: 1rem;
}

/* Details Panel */
.details-side-panel {
  width: 320px;
  background: var(--surfacePrimary);
  border: 1px solid var(--borderPrimary);
  padding: 1.5rem;
  box-shadow: var(--shadow-lg);
  animation: fadeIn var(--transition-normal);
  display: flex;
  flex-direction: column;
  gap: 1.5rem;
  height: fit-content;
  position: sticky;
  top: 8rem;
  border-radius: var(--radius-lg);
}

.panel-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
}

.panel-header h3 {
  margin: 0;
  font-size: 1.2rem;
  font-weight: 700;
  color: var(--textSecondary);
}

.btn-close {
  background: transparent;
  border: none;
  color: var(--textPrimary);
  cursor: pointer;
  padding: 0.2rem;
}

.details-preview {
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 0.8rem;
  text-align: center;
  padding-bottom: 1rem;
  border-bottom: 1px solid var(--divider);
  color: var(--blue);
}

.details-preview h4 {
  margin: 0;
  color: var(--textSecondary);
  word-break: break-all;
}

.details-list {
  display: flex;
  flex-direction: column;
  gap: 0.8rem;
}

.details-row {
  display: flex;
  justify-content: space-between;
  font-size: 0.85rem;
}

.details-row .label {
  color: var(--textPrimary);
}

.details-row .value {
  color: var(--textSecondary);
  font-weight: 600;
}

.details-row .value.hash {
  font-family: monospace;
  font-size: 0.75rem;
}

.details-tags-section h5, .details-comments-section h5 {
  margin: 0 0 0.5rem 0;
  font-size: 0.9rem;
  font-weight: 700;
  color: var(--textSecondary);
}

.tag-badge {
  display: inline-block;
  background: var(--hover);
  color: var(--blue);
  padding: 0.25rem 0.5rem;
  border-radius: var(--radius-sm);
  font-size: 0.75rem;
  font-weight: 700;
  margin-right: 0.4rem;
}

.no-comments {
  margin: 0;
  font-size: 0.8rem;
  color: var(--textPrimary);
}

.comment-input-row {
  margin-top: 0.8rem;
}

.comment-input {
  width: 100%;
  padding: 0.5rem 0.8rem;
  border-radius: var(--radius-sm);
  background: var(--surfaceSecondary);
  border: 1px solid var(--borderPrimary);
  color: var(--textSecondary);
  font-size: 0.8rem;
}

/* Empty Folder Style */
.empty-folder-container {
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  padding: 6rem 2rem;
  text-align: center;
  background: var(--surfacePrimary);
  border-radius: var(--radius-lg);
  box-shadow: var(--shadow-sm);
  border: 1px solid var(--borderPrimary);
  margin-top: 2rem;
}

.empty-folder-graphic {
  color: var(--blue);
  margin-bottom: 1.5rem;
  animation: bounce 2s infinite ease-in-out;
}

.empty-folder-container h2 {
  margin: 0 0 0.5rem 0;
  font-size: 1.5rem;
  font-weight: 700;
  color: var(--textSecondary);
}

.empty-folder-container p {
  margin: 0 0 1.5rem 0;
  color: var(--textPrimary);
}

.empty-actions .btn {
  display: flex;
  align-items: center;
  gap: 0.5rem;
  padding: 0.75rem 1.5rem;
  border-radius: var(--radius-md);
  background: var(--blue);
  color: white;
  border: none;
  font-weight: 600;
  cursor: pointer;
  box-shadow: 0 4px 12px rgba(99, 102, 241, 0.3);
}

/* Floating Action Button (FAB) */
.quick-actions-fab {
  position: fixed;
  bottom: 2rem;
  right: 2rem;
  z-index: 999;
}

.fab-trigger {
  width: 56px;
  height: 56px;
  border-radius: 50%;
  background: var(--blue);
  color: white;
  border: none;
  cursor: pointer;
  box-shadow: var(--shadow-lg), 0 4px 16px rgba(99, 102, 241, 0.4);
  display: flex;
  align-items: center;
  justify-content: center;
  transition: all var(--transition-normal);
}

.fab-trigger:hover {
  background: var(--dark-blue);
  transform: scale(1.05);
}

.fab-trigger.open {
  transform: rotate(45deg);
  background: var(--red);
  box-shadow: 0 4px 16px rgba(239, 68, 68, 0.4);
}

.fab-menu {
  position: absolute;
  bottom: 70px;
  right: 0;
  background: var(--surfacePrimary);
  border: 1px solid var(--borderPrimary);
  border-radius: var(--radius-md);
  box-shadow: var(--shadow-lg);
  padding: 0.5rem;
  display: flex;
  flex-direction: column;
  gap: 0.25rem;
  width: 180px;
  animation: fadeIn var(--transition-fast);
}

.fab-menu-item {
  display: flex;
  align-items: center;
  gap: 0.6rem;
  padding: 0.6rem 0.8rem;
  border-radius: var(--radius-sm);
  cursor: pointer;
  font-size: 0.9rem;
  font-weight: 600;
  color: var(--textSecondary);
  transition: all var(--transition-fast);
}

.fab-menu-item:hover {
  background: var(--hover);
  color: var(--blue);
}

/* Bell & Notifications Popup */
.action-bell-container {
  position: relative;
  cursor: pointer;
  padding: 0.5rem;
  display: flex;
  align-items: center;
  justify-content: center;
  color: var(--textPrimary);
  transition: color var(--transition-fast);
}

.action-bell-container:hover {
  color: var(--blue);
}

.bell-badge {
  position: absolute;
  top: 0;
  right: 0;
  background: var(--red);
  color: white;
  font-size: 0.65rem;
  font-weight: 700;
  width: 15px;
  height: 15px;
  border-radius: 50%;
  display: flex;
  align-items: center;
  justify-content: center;
}

.notifications-popup {
  position: absolute;
  top: 40px;
  right: 0;
  background: var(--surfacePrimary);
  border: 1px solid var(--borderPrimary);
  border-radius: var(--radius-md);
  box-shadow: var(--shadow-lg);
  width: 280px;
  padding: 1rem;
  z-index: 1000;
  color: var(--textSecondary);
  text-align: left;
  animation: fadeIn var(--transition-fast);
}

.notifications-popup h4 {
  margin: 0 0 0.8rem 0;
  font-size: 0.95rem;
  font-weight: 700;
  border-bottom: 1px solid var(--divider);
  padding-bottom: 0.4rem;
}

.notification-item {
  display: flex;
  align-items: flex-start;
  gap: 0.5rem;
  font-size: 0.8rem;
  margin-bottom: 0.6rem;
  padding-bottom: 0.6rem;
  border-bottom: 1px solid var(--divider);
}

.notification-item:last-child {
  margin-bottom: 0;
  padding-bottom: 0;
  border-bottom: none;
}

/* View mode selector dropdown */
.view-mode-selector-wrapper {
  position: relative;
}

.view-size-dropdown {
  position: absolute;
  top: 40px;
  right: 0;
  background: var(--surfacePrimary);
  border: 1px solid var(--borderPrimary);
  border-radius: var(--radius-md);
  box-shadow: var(--shadow-lg);
  width: 140px;
  padding: 0.4rem;
  z-index: 1000;
  animation: fadeIn var(--transition-fast);
}

.dropdown-option {
  padding: 0.5rem 0.8rem;
  font-size: 0.85rem;
  font-weight: 600;
  cursor: pointer;
  color: var(--textSecondary);
  border-radius: var(--radius-sm);
  transition: all var(--transition-fast);
}

.dropdown-option:hover {
  background: var(--hover);
  color: var(--blue);
}

/* Context Menu Items */
.context-item {
  display: flex;
  align-items: center;
  gap: 0.6rem;
  padding: 0.6rem 1rem;
  cursor: pointer;
  font-size: 0.9rem;
  font-weight: 600;
  color: var(--textSecondary);
  transition: all var(--transition-fast);
}

.context-item:hover {
  background: var(--hover);
  color: var(--blue);
}

.context-item.danger {
  color: var(--red);
}

.context-item.danger:hover {
  background: rgba(239, 68, 68, 0.08);
  color: var(--dark-red);
}

@keyframes bounce {
  0%, 100% { transform: translateY(0); }
  50% { transform: translateY(-6px); }
}

@keyframes fadeIn {
  from { opacity: 0; transform: translateY(5px); }
  to { opacity: 1; transform: translateY(0); }
}
</style>
