<script setup lang="ts">
import { computed, ref } from "vue";
import { BasiqButton, BasiqCard } from "basiq-ui";

const props = defineProps<{
  documentSource: string;
  feedbackUrl: string;
}>();

const emit = defineEmits<{
  back: [];
  restart: [];
}>();

const hasFeedbackUrl = computed(() => /^https?:\/\//.test(props.feedbackUrl));
const showSource = ref(false);

function openFeedback(): void {
  if (!hasFeedbackUrl.value) return;
  window.open(props.feedbackUrl, "_blank", "noopener,noreferrer");
}
</script>

<template>
  <section class="completion" aria-label="ウィザード完了">
    <BasiqCard title="ウィザードはここまでです">
      <div class="button-row">
        <BasiqButton tone="neutral" variant="outline" @click="emit('back')">
          最後のページに戻る
        </BasiqButton>
        <BasiqButton tone="neutral" variant="outline" @click="emit('restart')">
          最初から試す
        </BasiqButton>
      </div>
    </BasiqCard>

    <BasiqCard title="経験者のあなたに聞きたいこと">
      <ul class="question-list">
        <li>この流れで抜けている作業、または順番が違う作業は何ですか？</li>
        <li>毎回共通する作業と、講習会ごとに変わる作業はどれですか？</li>
        <li>自分の経験から1つ書くなら、どんなウィザードを書きたいですか？</li>
      </ul>
      <template #footer>
        <div class="feedback-action">
          <BasiqButton :disabled="!hasFeedbackUrl" @click="openFeedback">
            感想・改善案を送る
          </BasiqButton>
          <BasiqButton
            tone="neutral"
            variant="outline"
            :aria-expanded="showSource"
            aria-controls="wizard-source"
            @click="showSource = !showSource"
          >
            {{ showSource ? "Markdownを閉じる" : "ウィザードのMarkdownを見る" }}
          </BasiqButton>
        </div>
      </template>
    </BasiqCard>

    <BasiqCard v-if="showSource" id="wizard-source" title="ウィザードのMarkdown">
      <pre class="source-code"><code>{{ documentSource }}</code></pre>
    </BasiqCard>

    <BasiqCard title="次にできそうなこと">
      <ul class="next-list">
        <li>講習会 前日準備ウィザード</li>
        <li>当日の機材・配信準備ウィザード</li>
      </ul>
    </BasiqCard>
  </section>
</template>
