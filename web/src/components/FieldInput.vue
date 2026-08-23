<script setup lang="ts">
import type { WizardField } from "../types";

defineProps<{
  field: WizardField;
  value: string;
}>();

const emit = defineEmits<{
  update: [value: string];
  commit: [];
}>();

function readValue(event: Event): string {
  return (event.target as HTMLInputElement | HTMLTextAreaElement).value;
}
</script>

<template>
  <div class="field">
    <label class="field-label" :for="field.path">
      {{ field.label }}
    </label>
    <textarea
      v-if="field.kind === 'textarea'"
      :id="field.path"
      class="field-control field-textarea"
      :placeholder="field.placeholder"
      :value="value"
      @input="emit('update', readValue($event))"
      @change="emit('commit')"
    />
    <input
      v-else
      :id="field.path"
      class="field-control"
      :type="field.kind"
      :placeholder="field.placeholder"
      :value="value"
      @input="emit('update', readValue($event))"
      @change="emit('commit')"
    />
  </div>
</template>
