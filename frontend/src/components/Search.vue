<template>
  <div id="search" @click="open" v-bind:class="{ active, ongoing }">
    <div id="input">
      <button
        v-if="active"
        class="action"
        @click="close"
        :aria-label="closeButtonTitle"
        :title="closeButtonTitle"
      >
        <lucide-icon v-if="ongoing" name="close" size="18" />
        <lucide-icon v-else name="chevron-down" size="18" style="transform: rotate(90deg)" />
      </button>
      <lucide-icon v-else name="search" size="18" />
      <input
        type="text"
        @keyup.exact="keyup"
        @keyup.enter="submit"
        ref="input"
        :autofocus="active"
        v-model.trim="prompt"
        :aria-label="$t('search.search')"
        :placeholder="$t('search.search')"
      />
      <lucide-icon
        v-show="ongoing"
        name="refresh"
        size="18"
        class="spin"
        style="display: inline-block"
      />
      <span style="margin-top: 5px" v-show="results.length > 0">
        {{ results.length }}
      </span>
    </div>

    <div id="result" ref="result">
      <div>
        <template v-if="isEmpty">
          <p>{{ text }}</p>

          <template v-if="prompt.length === 0">
            <div class="search-filters-container">
              <h3>Quick Filters</h3>
              <div class="search-filters-grid">
                <div class="filter-chip" @click="init('type:image')">
                  <lucide-icon name="image" size="16" />
                  <span>Images</span>
                </div>
                <div class="filter-chip" @click="init('type:video')">
                  <lucide-icon name="video" size="16" />
                  <span>Videos</span>
                </div>
                <div class="filter-chip" @click="init('type:doc')">
                  <lucide-icon name="file-text" size="16" />
                  <span>Documents</span>
                </div>
                <div class="filter-chip" @click="init('type:dir')">
                  <lucide-icon name="folder" size="16" />
                  <span>Folders</span>
                </div>
                <div class="filter-chip" @click="init('modified:last7days')">
                  <lucide-icon name="clock" size="16" />
                  <span>Recent</span>
                </div>
                <div class="filter-chip" @click="init('size>100MB')">
                  <lucide-icon name="database" size="16" />
                  <span>Size &gt; 100MB</span>
                </div>
                <div class="filter-chip" @click="init('type:pdf')">
                  <lucide-icon name="file" size="16" />
                  <span>PDF</span>
                </div>
                <div class="filter-chip" @click="init('type:docx')">
                  <lucide-icon name="file-text" size="16" />
                  <span>Word</span>
                </div>
                <div class="filter-chip" @click="init('type:xlsx')">
                  <lucide-icon name="file-spreadsheet" size="16" />
                  <span>Excel</span>
                </div>
              </div>
            </div>
          </template>
        </template>
        <ul v-show="results.length > 0">
          <li v-for="(s, k) in filteredResults" :key="k">
            <router-link v-on:click="close" :to="s.url">
              <lucide-icon v-if="s.dir" name="folder" size="18" />
              <lucide-icon v-else name="file" size="18" />
              <span>./{{ s.path }}</span>
            </router-link>
          </li>
        </ul>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { useFileStore } from "@/stores/file";
import { useLayoutStore } from "@/stores/layout";

import url from "@/utils/url";
import { search } from "@/api";
import { computed, inject, onMounted, ref, watch, onUnmounted } from "vue";
import { useI18n } from "vue-i18n";
import { useRoute } from "vue-router";
import { storeToRefs } from "pinia";
import { StatusError } from "@/api/utils";
import LucideIcon from "@/components/LucideIcon.vue";

const layoutStore = useLayoutStore();
const fileStore = useFileStore();
let searchAbortController = new AbortController();

const { currentPromptName } = storeToRefs(layoutStore);

const prompt = ref<string>("");
const active = ref<boolean>(false);
const ongoing = ref<boolean>(false);
const results = ref<any[]>([]);
const reload = ref<boolean>(false);
const resultsCount = ref<number>(50);

const $showError = inject<IToastError>("$showError")!;

const input = ref<HTMLInputElement | null>(null);
const result = ref<HTMLElement | null>(null);

const { t } = useI18n();

const route = useRoute();

watch(currentPromptName, (newVal, oldVal) => {
  active.value = newVal === "search";

  if (oldVal === "search" && !active.value) {
    if (reload.value) {
      fileStore.reload = true;
    }

    document.body.style.overflow = "auto";
    reset();
    prompt.value = "";
    active.value = false;
    input.value?.blur();
  } else if (active.value) {
    reload.value = false;
    input.value?.focus();
    document.body.style.overflow = "hidden";
  }
});

watch(prompt, () => {
  reset();
});

// ...mapState(useFileStore, ["isListing"]),
// ...mapState(useLayoutStore, ["show"]),
// ...mapWritableState(useFileStore, { sReload: "reload" }),

const isEmpty = computed(() => {
  return results.value.length === 0;
});
const text = computed(() => {
  if (ongoing.value) {
    return "";
  }

  return prompt.value === ""
    ? t("search.typeToSearch")
    : t("search.pressToSearch");
});
const filteredResults = computed(() => {
  return results.value.slice(0, resultsCount.value);
});

const closeButtonTitle = computed(() => {
  return ongoing.value ? t("buttons.stopSearch") : t("buttons.close");
});

onMounted(() => {
  if (result.value === null) {
    return;
  }
  result.value.addEventListener("scroll", (event: Event) => {
    if (
      (event.target as HTMLElement).offsetHeight +
        (event.target as HTMLElement).scrollTop >=
      (event.target as HTMLElement).scrollHeight - 100
    ) {
      resultsCount.value += 50;
    }
  });
});

onUnmounted(() => {
  abortLastSearch();
});

const open = () => {
  !active.value && layoutStore.showHover("search");
};

const close = (event: Event) => {
  if (ongoing.value) {
    abortLastSearch();
    ongoing.value = false;
  } else {
    event.stopPropagation();
    event.preventDefault();
    layoutStore.closeHovers();
  }
};

const keyup = (event: KeyboardEvent) => {
  if (event.key === "Escape") {
    close(event);
    return;
  }
  results.value.length = 0;
};

const init = (string: string) => {
  prompt.value = `${string} `;
  input.value !== null ? input.value.focus() : "";
};

const reset = () => {
  abortLastSearch();
  ongoing.value = false;
  resultsCount.value = 50;
  results.value = [];
};

const abortLastSearch = () => {
  searchAbortController.abort();
};

const submit = async (event: Event) => {
  event.preventDefault();

  if (prompt.value === "") {
    return;
  }

  let path = route.path;
  if (!fileStore.isListing) {
    path = url.removeLastDir(path) + "/";
  }

  ongoing.value = true;

  try {
    abortLastSearch();
    searchAbortController = new AbortController();
    results.value = [];
    await search(path, prompt.value, searchAbortController.signal, (item) =>
      results.value.push(item)
    );
  } catch (error: any) {
    if (error instanceof StatusError && error.is_canceled) {
      return;
    }
    $showError(error);
  }

  ongoing.value = false;
};
</script>

<style scoped>
.search-filters-container {
  padding: 1rem 1.5rem;
  border-top: 1px solid var(--divider);
}

.search-filters-container h3 {
  font-size: 0.9rem;
  font-weight: 700;
  color: var(--textSecondary);
  margin-top: 0;
  margin-bottom: 0.8rem;
}

.search-filters-grid {
  display: grid;
  grid-template-columns: repeat(3, 1fr);
  gap: 0.6rem;
}

@media (max-width: 480px) {
  .search-filters-grid {
    grid-template-columns: repeat(2, 1fr);
  }
}

.filter-chip {
  display: flex;
  align-items: center;
  gap: 0.5rem;
  padding: 0.6rem 0.8rem;
  background: var(--surfaceSecondary);
  border: 1px solid var(--borderPrimary);
  border-radius: var(--radius-sm);
  cursor: pointer;
  font-size: 0.85rem;
  font-weight: 600;
  color: var(--textSecondary);
  transition: all var(--transition-fast);
}

.filter-chip:hover {
  border-color: var(--borderSecondary);
  background: var(--hover);
  color: var(--blue);
  transform: translateY(-1px);
}
</style>
