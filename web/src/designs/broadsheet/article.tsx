import type { ReactNode } from "react";
import { useTranslation } from "react-i18next";

import { classNames } from "@utils/utils";

import { Kicker } from "./ui";

interface ArticleProps {
  kicker: string;
  title: string;
  lead: string;
  children: ReactNode;
}

// Article is the long read: the same head as any screen, then numbered sections hung from rules.
export const Article = ({ kicker, title, lead, children }: ArticleProps) => (
  <article>
    <header>
      <Kicker tone="accent">{kicker}</Kicker>
      <h1 tabIndex={-1} className="broadsheet-display mt-3 text-ink focus:outline-none">{title}</h1>
      <p className="broadsheet-deck mt-5 max-w-[52rem] text-ink-2">{lead}</p>
    </header>
    <div className="mt-10 lg:mt-12">{children}</div>
  </article>
);

interface SectionProps {
  number: number;
  title: string;
  children: ReactNode;
}

// Section carries its number in the margin on a wide page and above its head on a narrow one.
export function Section({ number, title, children }: SectionProps) {
  const { i18n } = useTranslation();
  const numeral = new Intl.NumberFormat(i18n.language, { minimumIntegerDigits: 2 }).format(number);

  return (
    <section className={classNames("pt-3 pb-12 lg:grid lg:grid-cols-12 lg:gap-x-10 lg:pb-[4.5rem]", number === 1 ? "border-t-[3px] border-ink" : "border-t border-line")}>
      <p className="broadsheet-numeral text-ink-3 lg:col-span-2" aria-hidden="true">{numeral}</p>
      <div className="mt-3 min-w-0 lg:col-span-7 lg:mt-0">
        <h2 className="broadsheet-head text-ink">{title}</h2>
        <div className="mt-6 space-y-4 text-ink-2">{children}</div>
      </div>
    </section>
  );
}

interface SmallProps {
  children: ReactNode;
}

export const Small = ({ children }: SmallProps) => (
  <p className="broadsheet-small text-ink-3">{children}</p>
);
