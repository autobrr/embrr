import { useSyncExternalStore } from "react";

// A toast library would inject a <style> tag, which the CSP blocks, so this is a small own one.

export type ToastType = "success" | "error";

export interface ToastItem {
  id: number;
  type: ToastType;
  message: string;
}

const TOAST_MS = 3200;

let toasts: ToastItem[] = [];
let nextId = 1;
const listeners = new Set<() => void>();

const emit = () => listeners.forEach((listener) => listener());

export const dismissToast = (id: number) => {
  toasts = toasts.filter((t) => t.id !== id);
  emit();
};

export const toast = (message: string, type: ToastType = "success") => {
  const id = nextId++;

  // A second toast of the same text replaces the first, so repeated copies don't stack.
  toasts = [...toasts.filter((t) => t.message !== message), { id, type, message }].slice(-3);
  emit();

  setTimeout(() => dismissToast(id), TOAST_MS);
};

const subscribe = (listener: () => void) => {
  listeners.add(listener);

  return () => listeners.delete(listener);
};

export const useToasts = () => useSyncExternalStore(subscribe, () => toasts);
