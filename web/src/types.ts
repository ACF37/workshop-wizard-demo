export interface Course {
  name: string;
  description: string;
  target: string;
  goal: string;
  datetime: string;
  location: string;
}

export interface WizardField {
  path: string;
  label: string;
  kind: "text" | "textarea" | "datetime-local";
  placeholder: string;
  required: boolean;
}

export type WizardNodeType =
  | "heading"
  | "paragraph"
  | "input"
  | "value"
  | "task"
  | "copy"
  | "code";

export interface WizardNode {
  type: WizardNodeType;
  text: string;
  path: string;
  taskId: string;
  level: number;
  checkedByDefault: boolean;
}

export interface WizardPage {
  id: string;
  title: string;
  nodes: WizardNode[];
  source: string;
}

export interface WizardDocument {
  pages: WizardPage[];
  source: string;
  fields: WizardField[];
}

export interface WizardResponse {
  document: WizardDocument;
  feedbackUrl: string;
}

export interface WizardRun {
  id: string;
  course: Course;
  tasks: Record<string, boolean>;
  currentPage: number;
  completed: boolean;
}

export interface RunPatch {
  course?: Partial<Course>;
  tasks?: Record<string, boolean>;
  currentPage?: number;
  completed?: boolean;
}
