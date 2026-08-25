<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref } from "vue";
import { BasiqButton, BasiqCard, BasiqThemeProvider } from "basiq-ui";
import { ApiError, createRun, getRun, getWizard, patchRun } from "./api";
import CompletionView from "./components/CompletionView.vue";
import WizardNode from "./components/WizardNode.vue";
import type { Course, RunPatch, WizardDocument, WizardRun } from "./types";
import { courseKey, expandValues } from "./value";

const runStorageKey = "workshop-wizard-demo.run-id";

const wizardDocument = ref<WizardDocument | null>(null);
const feedbackUrl = ref("");
const run = ref<WizardRun | null>(null);
const loading = ref(true);
const loadError = ref("");
const saveError = ref("");

let pendingCourse: Partial<Course> = {};
let saveTimer: number | undefined;
let saveQueue: Promise<void> = Promise.resolve();

const currentPage = computed(() => {
  if (!wizardDocument.value || !run.value) return null;
  return (
    wizardDocument.value.pages[run.value.currentPage] ?? wizardDocument.value.pages[0] ?? null
  );
});

const progressText = computed(() => {
  if (!wizardDocument.value || !run.value) return "";
  return `${run.value.currentPage + 1} / ${wizardDocument.value.pages.length}`;
});

const currentPageTitle = computed(() => {
  if (!currentPage.value || !run.value) return "";
  return expandValues(currentPage.value.title, run.value.course);
});

async function startNewRun(): Promise<WizardRun> {
  const created = await createRun();
  localStorage.setItem(runStorageKey, created.id);
  return created;
}

async function loadRun(): Promise<WizardRun> {
  const savedId = localStorage.getItem(runStorageKey);
  if (!savedId) return startNewRun();

  try {
    return await getRun(savedId);
  } catch (error) {
    if (error instanceof ApiError && error.status === 404) {
      return startNewRun();
    }
    throw error;
  }
}

async function initialize(): Promise<void> {
  loading.value = true;
  loadError.value = "";
  try {
    const wizard = await getWizard();
    wizardDocument.value = wizard.document;
    feedbackUrl.value = wizard.feedbackUrl;
    run.value = await loadRun();
  } catch (error) {
    loadError.value = error instanceof Error ? error.message : "デモを読み込めませんでした。";
  } finally {
    loading.value = false;
  }
}

function enqueuePatch(patch: RunPatch): void {
  const id = run.value?.id;
  if (!id) return;

  saveQueue = saveQueue.then(async () => {
    try {
      await patchRun(id, patch);
      saveError.value = "";
    } catch (error) {
      saveError.value =
        error instanceof Error ? error.message : "変更を保存できませんでした。";
    }
  });
}

function flushCourse(): void {
  window.clearTimeout(saveTimer);
  if (Object.keys(pendingCourse).length === 0) return;
  const patch = pendingCourse;
  pendingCourse = {};
  enqueuePatch({ course: patch });
}

function updateField(path: string, value: string): void {
  if (!run.value) return;
  const key = courseKey(path);
  if (!key) return;

  run.value.course[key] = value;
  pendingCourse[key] = value;
  window.clearTimeout(saveTimer);
  saveTimer = window.setTimeout(flushCourse, 180);
}

function toggleTask(taskId: string, completed: boolean): void {
  if (!run.value) return;
  run.value.tasks[taskId] = completed;
  enqueuePatch({ tasks: { [taskId]: completed } });
}

function goToPage(page: number): void {
  if (!run.value || !wizardDocument.value) return;
  flushCourse();
  const boundedPage = Math.max(0, Math.min(page, wizardDocument.value.pages.length - 1));
  run.value.currentPage = boundedPage;
  enqueuePatch({ currentPage: boundedPage });
  window.scrollTo({ top: 0, behavior: "smooth" });
}

function complete(): void {
  if (!run.value) return;
  flushCourse();
  run.value.completed = true;
  enqueuePatch({ completed: true });
  window.scrollTo({ top: 0, behavior: "smooth" });
}

function backFromCompletion(): void {
  if (!run.value) return;
  run.value.completed = false;
  enqueuePatch({ completed: false });
}

async function restart(): Promise<void> {
  flushCourse();
  await saveQueue;
  try {
    run.value = await startNewRun();
    saveError.value = "";
    window.scrollTo({ top: 0, behavior: "smooth" });
  } catch (error) {
    saveError.value = error instanceof Error ? error.message : "最初からやり直せませんでした。";
  }
}

function handleVisibilityChange(): void {
  if (document.visibilityState === "hidden") flushCourse();
}

onMounted(() => {
  void initialize();
  window.addEventListener("visibilitychange", handleVisibilityChange);
});

onBeforeUnmount(() => {
  flushCourse();
  window.clearTimeout(saveTimer);
  window.removeEventListener("visibilitychange", handleVisibilityChange);
});
</script>

<template>
  <BasiqThemeProvider mode="light" class="theme-root">
    <main class="app-shell">
      <BasiqCard v-if="loading" title="デモを準備しています">
        <p>ウィザードと前回の入力を読み込んでいます。</p>
      </BasiqCard>

      <BasiqCard v-else-if="loadError" title="デモを読み込めませんでした">
        <p class="inline-error" role="alert">{{ loadError }}</p>
        <template #footer>
          <BasiqButton @click="initialize">もう一度読み込む</BasiqButton>
        </template>
      </BasiqCard>

      <template v-else-if="wizardDocument && run">
        <p v-if="saveError" class="save-error" role="alert">{{ saveError }}</p>

        <CompletionView
          v-if="run.completed"
          :document-source="wizardDocument.source"
          :feedback-url="feedbackUrl"
          @back="backFromCompletion"
          @restart="restart"
        />

        <template v-else-if="currentPage">
          <div class="progress-row" aria-label="ウィザードの進捗">
            <span>ステップ {{ progressText }}</span>
          </div>

          <BasiqCard :title="currentPageTitle">
            <div class="wizard-content">
              <WizardNode
                v-for="(node, index) in currentPage.nodes"
                :key="`${currentPage.id}-${index}`"
                :node="node"
                :fields="wizardDocument.fields"
                :course="run.course"
                :task-states="run.tasks"
                @update-field="updateField"
                @commit-field="flushCourse"
                @toggle-task="toggleTask"
              />
            </div>
          </BasiqCard>

          <nav class="navigation" aria-label="ウィザードのページ移動">
            <BasiqButton
              tone="neutral"
              variant="outline"
              :disabled="run.currentPage === 0"
              @click="goToPage(run.currentPage - 1)"
            >
              前へ
            </BasiqButton>
            <BasiqButton
              v-if="run.currentPage < wizardDocument.pages.length - 1"
              @click="goToPage(run.currentPage + 1)"
            >
              次へ
            </BasiqButton>
            <BasiqButton v-else @click="complete">完了する</BasiqButton>
          </nav>
        </template>
      </template>
    </main>
  </BasiqThemeProvider>
</template>
