import { useState, type ReactNode } from "react";
import { Link } from "@tanstack/react-router";
import { useTranslation } from "react-i18next";
import { ChevronDown, List } from "lucide-react";

interface GuideProps {
  title: string;
  eyebrow: string;
  lead: string;
  sections: Record<string, string>;
  children: ReactNode;
}

export function Guide({ title, eyebrow, lead, sections, children }: GuideProps) {
  const { t } = useTranslation();
  const [open, setOpen] = useState(false);

  return (
    <article className="guide">
      <header>
        <p className="eyebrow text-ember">{eyebrow}</p>
        <h1 className="mt-2 font-semibold">{title}</h1>
        <p className="mx-auto mt-4 max-w-2xl text-pretty leading-relaxed text-ink-2">{lead}</p>
      </header>
      <aside>
        <button type="button" aria-controls="contents" aria-expanded={open} onClick={() => setOpen(!open)}>
          <List className="size-4" aria-hidden="true"/>
          {t("nav.contents")}
          <ChevronDown className="ms-auto size-4" aria-hidden="true"/>
        </button>
        <nav id="contents" aria-label={t("nav.contents")}>
          {Object.entries(sections).map(([id, label], index) => (
            <Link key={id} to="." hash={id} activeOptions={{ includeHash: true }} onClick={() => setOpen(false)}>
              <span aria-hidden="true">{String(index + 1).padStart(2, "0")}</span>
              {label}
            </Link>
          ))}
        </nav>
      </aside>
      <div className="guide-body">{children}</div>
    </article>
  );
}

interface SectionProps {
  id: string;
  title: string;
  children: ReactNode;
}

export const Section = ({ id, title, children }: SectionProps) => (
  <section id={id} tabIndex={-1} className="focus:outline-none">
    <h2 className="mb-4 font-semibold">{title}</h2>
    <div className="space-y-3 text-[15px] leading-relaxed text-ink-2">{children}</div>
  </section>
);
