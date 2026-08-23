<script setup lang="ts">
import { onBeforeUnmount, ref } from "vue";
import { BasiqButton, BasiqCard } from "basiq-ui";

const props = defineProps<{
  text: string;
}>();

const state = ref<"idle" | "copied" | "error">("idle");
let resetTimer: number | undefined;

function fallbackCopy(text: string): boolean {
  const textarea = document.createElement("textarea");
  textarea.value = text;
  textarea.style.position = "fixed";
  textarea.style.opacity = "0";
  document.body.appendChild(textarea);
  textarea.select();
  const copied = document.execCommand("copy");
  textarea.remove();
  return copied;
}

async function copy(): Promise<void> {
  try {
    if (navigator.clipboard?.writeText) {
      await navigator.clipboard.writeText(props.text);
    } else if (!fallbackCopy(props.text)) {
      throw new Error("copy failed");
    }
    state.value = "copied";
  } catch {
    state.value = "error";
  }

  window.clearTimeout(resetTimer);
  resetTimer = window.setTimeout(() => {
    state.value = "idle";
  }, 2200);
}

onBeforeUnmount(() => window.clearTimeout(resetTimer));
</script>

<template>
  <BasiqCard>
    <pre class="copy-text" aria-label="コピーする文面">{{ text }}</pre>
    <template #footer>
      <div class="copy-action">
        <BasiqButton type="button" @click="copy">
          {{ state === "copied" ? "コピーしました" : "文面をコピー" }}
        </BasiqButton>
        <span v-if="state === 'error'" class="inline-error" role="alert">
          コピーできませんでした。文面を選択してコピーしてください。
        </span>
      </div>
    </template>
  </BasiqCard>
</template>
