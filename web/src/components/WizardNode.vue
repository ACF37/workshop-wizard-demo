<script setup lang="ts">
import { computed } from "vue";
import { BasiqToggleButton } from "basiq-ui";
import type { Course, WizardField, WizardNode } from "../types";
import { courseValue, expandValues } from "../value";
import CopyBlock from "./CopyBlock.vue";
import FieldInput from "./FieldInput.vue";

const props = defineProps<{
  node: WizardNode;
  fields: WizardField[];
  course: Course;
  taskStates: Record<string, boolean>;
}>();

const emit = defineEmits<{
  updateField: [path: string, value: string];
  commitField: [];
  toggleTask: [taskId: string, completed: boolean];
}>();

const field = computed(() => props.fields.find((item) => item.path === props.node.path));
const expandedText = computed(() => expandValues(props.node.text, props.course));
const headingTag = computed(() => (props.node.level >= 3 ? "h3" : "h2"));
</script>

<template>
  <component
    :is="headingTag"
    v-if="node.type === 'heading' && node.level > 1"
    class="section-heading"
  >
    {{ expandedText }}
  </component>

  <p v-else-if="node.type === 'paragraph'" class="wizard-paragraph">
    {{ expandedText }}
  </p>

  <FieldInput
    v-else-if="node.type === 'input' && field"
    :field="field"
    :value="courseValue(course, node.path)"
    @update="emit('updateField', node.path, $event)"
    @commit="emit('commitField')"
  />

  <output v-else-if="node.type === 'value'" class="value-preview">
    {{ courseValue(course, node.path) || "（未入力）" }}
  </output>

  <div v-else-if="node.type === 'task'" class="task-row">
    <BasiqToggleButton
      :aria-label="taskStates[node.taskId] ? '完了から未完了に戻す' : '完了にする'"
      :model-value="Boolean(taskStates[node.taskId])"
      @update:model-value="emit('toggleTask', node.taskId, $event)"
    >
      {{ taskStates[node.taskId] ? "✓" : "○" }}
    </BasiqToggleButton>
    <span :class="{ 'task-completed': taskStates[node.taskId] }">
      {{ expandedText }}
    </span>
  </div>

  <CopyBlock v-else-if="node.type === 'copy'" :text="expandedText" />

  <pre v-else-if="node.type === 'code'" class="code-block"><code>{{ node.text }}</code></pre>
</template>
