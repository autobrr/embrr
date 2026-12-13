import { useId } from "react";
import { useTranslation } from "react-i18next";
import { ChevronDown, Clock3, File as FileIcon, FileArchive, FileImage, FileText, Paperclip, Upload, X } from "lucide-react";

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

  if (file) {
    const Icon = fileIcon(file.type);

    return (
      <div className="flex w-full items-center gap-2 rounded-lg bg-surface-2 p-1">
        <div className="flex size-10 shrink-0 items-center justify-center rounded-lg bg-ember-soft text-ember">
          <Icon className="size-5" aria-hidden="true"/>
        </div>
        <div className="min-w-0 flex-1">
          <p className="truncate text-sm font-medium text-ink" dir="auto" title={file.name}>{file.name}</p>
          <p className="text-xs text-ink-3">{formatBytes(file.size, i18n.language)}</p>
        </div>
        <button
          type="button"
          onClick={onClear}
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
        title={t("file.limit", { size: formatBytes(maxBytes, i18n.language) })}
        className={classNames("attach", disabled ? "cursor-not-allowed opacity-60" : "cursor-pointer")}
      >
        {dragging
          ? <Upload className="size-4 shrink-0" aria-hidden="true"/>
          : <Paperclip className="size-4 shrink-0" aria-hidden="true"/>}
        {dragging ? t("file.drop") : t("file.choose")}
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

export function LifetimePicker({ options, value, onChange, disabled, format }: LifetimePickerProps) {
  const { t } = useTranslation("create");

  return (
    <label className="lifetime">
      <span><Clock3 className="size-[17px]" aria-hidden="true"/>{t("lifetime.label")}</span>
      <span className="select-overlay duration">
        {format(value)}
        <ChevronDown className="size-4" aria-hidden="true"/>
        <select aria-label={t("lifetime.label")} disabled={disabled} value={value} onChange={(e) => onChange(Number(e.target.value))}>
          {options.map((seconds) => <option key={seconds} value={seconds}>{format(seconds)}</option>)}
        </select>
      </span>
    </label>
  );
}
