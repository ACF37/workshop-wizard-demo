import type { Course } from "./types";

const valuePattern = /\[\[\s*(course\.[a-zA-Z][\w]*)\s*\]\]/g;

export function courseValue(course: Course, path: string): string {
  if (!path.startsWith("course.")) return "";
  const key = path.slice("course.".length) as keyof Course;
  return typeof course[key] === "string" ? course[key] : "";
}

export function expandValues(text: string, course: Course): string {
  return text.replace(valuePattern, (_match, path: string) => {
    const value = courseValue(course, path);
    if (!value) return "（未入力）";
    return path === "course.datetime" ? formatDatetime(value) : value;
  });
}

function formatDatetime(value: string): string {
  const date = new Date(value);
  if (Number.isNaN(date.getTime())) return value;
  return new Intl.DateTimeFormat("ja-JP", {
    dateStyle: "long",
    timeStyle: "short",
  }).format(date);
}

export function courseKey(path: string): keyof Course | null {
  if (!path.startsWith("course.")) return null;
  const key = path.slice("course.".length);
  if (["name", "description", "target", "goal", "datetime", "location"].includes(key)) {
    return key as keyof Course;
  }
  return null;
}
