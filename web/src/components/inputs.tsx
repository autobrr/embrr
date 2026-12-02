import { useId, useRef } from "react";
import { useTranslation } from "react-i18next";
import { File as FileIcon, FileArchive, FileImage, FileText, Paperclip, Upload, X } from "lucide-react";

import { classNames, formatBytes } from "@utils/utils";

const fileIcon = (type: string) => {
  if (type.startsWith("image/")) {
    return FileImage;
  }

  if (type.startsWith("text/") || type === "application/pdf" || type === "application/json") {
    return FileText;
  }

  if (/zip|tar|gzip|compressed|7z|rar/.test(type)) {
    return FileArchive;
  }

  return FileIcon;
};

interface FileFieldProps {
  file: File | null;
  dragging: boolean;
  maxBytes: number;
  disabled?: boolean;
  onPick: (file: File) => void;
  onClear: () => void;
}

// FileField picks the one file of a secret. The form around it takes a drop anywhere, and tells it
// through dragging so the whole card can light up.
export function FileField({ file, dragging, maxBytes, disabled, onPick, onClear }: FileFieldProps) {
  const { t, i18n } = useTranslation("create");
  const inputId = useId();
  const inputRef = useRef<HTMLInputElement>(null);

  if (file) {
    const Icon = fileIcon(file.type);

    return (
      <div className="flex items-center gap-3 rounded-xl border border-line bg-surface-2 p-3">
        <div className="flex size-10 shrink-0 items-center justify-center rounded-lg bg-ember-soft text-ember">
          <Icon className="size-5" aria-hidden="true"/>
        </div>
        <div className="min-w-0 flex-1">
          <p className="truncate text-sm font-medium text-ink" dir="auto" title={file.name}>{file.name}</p>
          <p className="text-xs text-ink-3">{formatBytes(file.size, i18n.language)}</p>
        </div>
        <button
          type="button"
          onClick={() => {
            onClear();
            if (inputRef.current) {
              inputRef.current.value = "";
            }
          }}
          disabled={disabled}
          className="inline-flex size-9 items-center justify-center rounded-lg text-ink-3 transition hover:bg-surface hover:text-ink cursor-pointer disabled:cursor-not-allowed"
        >
          <X className="size-4" aria-hidden="true"/>
          <span className="sr-only">{t("file.remove", { name: file.name })}</span>
        </button>
      </div>
    );
  }

  return (
    <div>
      <input
        ref={inputRef}
        id={inputId}
        type="file"
        className="peer sr-only"
        disabled={disabled}
        onChange={(e) => {
          const picked = e.target.files?.[0];
          if (picked) {
            onPick(picked);
          }
          e.target.value = "";
        }}
      />
      <label
        htmlFor={inputId}
        className={classNames(
          "flex items-center gap-3 rounded-xl border border-dashed px-4 py-3.5 text-sm transition peer-focus-visible:outline-2 peer-focus-visible:outline-offset-2 peer-focus-visible:outline-ember",
          dragging ? "border-ember bg-ember-soft text-ink" : "border-line-strong text-ink-2 hover:border-ink-3 hover:bg-surface-2",
          disabled ? "cursor-not-allowed opacity-60" : "cursor-pointer"
        )}
      >
        {dragging
          ? <Upload className="size-4 shrink-0 text-ember" aria-hidden="true"/>
          : <Paperclip className="size-4 shrink-0 text-ink-3" aria-hidden="true"/>}
        <span className="flex-1">
          {dragging ? t("file.drop") : (
            <>
              <span className="font-medium text-ink">{t("file.choose")}</span>{" "}
              <span>{t("file.orDrop")}</span>
            </>
          )}
        </span>
        <span className="shrink-0 text-xs text-ink-3">{t("file.limit", { size: formatBytes(maxBytes, i18n.language) })}</span>
      </label>
    </div>
  );
}

interface LifetimePickerProps {
  options: number[];
  value: number;
  onChange: (seconds: number) => void;
  disabled?: boolean;
  format: (seconds: number) => string;
}

// LifetimePicker is a radio group, so arrow keys move between lifetimes as a screen reader expects.
export function LifetimePicker({ options, value, onChange, disabled, format }: LifetimePickerProps) {
  const { t } = useTranslation("create");
  const name = useId();

  return (
    <fieldset disabled={disabled}>
      <legend className="mb-2 text-sm font-medium text-ink">{t("lifetime.label")}</legend>
      <div className={classNames("grid gap-1.5 rounded-xl border border-line bg-surface-2 p-1", options.length > 3 ? "grid-cols-3 sm:grid-cols-6" : "grid-cols-3")}>
        {options.map((seconds) => (
          <label key={seconds} className="relative cursor-pointer has-disabled:cursor-not-allowed">
            <input
              type="radio"
              name={name}
              value={seconds}
              checked={seconds === value}
              onChange={() => onChange(seconds)}
              className="peer sr-only"
            />
            <span className="flex h-9 items-center justify-center rounded-lg px-2 text-sm whitespace-nowrap text-ink-2 transition peer-checked:bg-surface peer-checked:font-semibold peer-checked:text-ink peer-checked:shadow-sm peer-checked:ring-1 peer-checked:ring-line-strong peer-focus-visible:outline-2 peer-focus-visible:outline-offset-1 peer-focus-visible:outline-ember hover:text-ink">
              {format(seconds)}
            </span>
          </label>
        ))}
      </div>
    </fieldset>
  );
}
