import type { ComponentType, DOMAttributes, InputHTMLAttributes, ReactNode, SubmitEventHandler, TextareaHTMLAttributes } from "react";

import type { Envelope } from "@lib/secret";

// A design is the look of the app: every screen, drawn from the state the pages hand it. It holds
// no logic of its own. The pages in src/pages own the state and the protocol, so a design can be
// swapped at runtime and deleted without touching them.
//
// Every Layout renders its children inside <main id="main">, and every screen has one <h1> with
// tabIndex={-1}: the pages move the focus there when the state changes.
export interface Design {
  Layout: ComponentType<LayoutProps>;
  Compose: ComponentType<ComposeProps>;
  Sealed: ComponentType<SealedProps>;
  View: ComponentType<ViewProps>;
  HowItWorks: ComponentType;
  Cli: ComponentType;
  NotFound: ComponentType;
}

export interface LayoutProps {
  children: ReactNode;
}

export type ComposePhase = "idle" | "encrypting" | "uploading";

export interface ComposeProps {
  // Spread textProps on the <textarea> and fileProps on the <input type="file">. They carry the
  // value, the handlers and the attributes that keep a secret out of spell checkers and autofill.
  textProps: TextareaHTMLAttributes<HTMLTextAreaElement>;
  fileProps: InputHTMLAttributes<HTMLInputElement>;
  // Spread dropProps on the element a file can be dropped on. dragging is true while one is over it.
  dropProps: Pick<DOMAttributes<HTMLElement>, "onDragEnter" | "onDragLeave" | "onDragOver" | "onDrop">;
  dragging: boolean;

  text: string;
  file: File | null;
  onClearFile: () => void;

  // Lifetimes this server allows, in seconds, shortest first.
  lifetimes: number[];
  ttl: number;
  onTtl: (seconds: number) => void;

  phase: ComposePhase;
  busy: boolean;
  empty: boolean;

  // size is the plaintext so far and maxSize the largest the server takes, both in bytes.
  size: number;
  maxSize: number;
  tooLarge: boolean;

  // error is a translated message, or null.
  error: string | null;

  // onSubmit is the form's submit handler.
  onSubmit: SubmitEventHandler<HTMLFormElement>;
}

export interface SealedProps {
  link: string;
  // id is the part of the link the server knows, and size the bytes it stores.
  id: string;
  size: number;
  // What went in: the lifetime that was asked for, in seconds, the name of the attached file, and
  // whether there was text.
  ttl: number;
  fileName: string | null;
  hasText: boolean;
  expiresAt: Date;
  // Spread linkProps on an <input> that shows the link: read only, left to right, selected on focus.
  linkProps: InputHTMLAttributes<HTMLInputElement>;
  canShare: boolean;
  onShare: () => void;
  onReset: () => void;
}

export type ViewState =
  | { kind: "checking" }
  | { kind: "invalid" }
  | { kind: "waiting"; expiresAt?: Date }
  | { kind: "revealing"; expiresAt?: Date }
  | { kind: "revealed"; envelope: Envelope }
  | { kind: "gone" }
  | { kind: "unreachable"; during: "check" | "reveal" }
  | { kind: "unreadable" };

export interface ViewProps {
  id: string;
  state: ViewState;
  onReveal: () => void;
  onRetry: () => void;
}
