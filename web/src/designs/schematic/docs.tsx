import type { ReactNode } from "react";
import { Link } from "@tanstack/react-router";
import { useTranslation } from "react-i18next";

import { CodeBlock } from "./ui";
import { LABEL } from "./styles";

interface DocsPageProps {
  route: "/how-it-works" | "/cli";
  eyebrow: string;
  title: string;
  lead: string;
  sections: ReadonlyArray<{ id: string; title: string }>;
  children: ReactNode;
}

// DocsPage is a reading page laid out like an app's documentation: the list of sections stays in
// view at the start on a wide screen, and the text keeps a narrow measure.
export function DocsPage({ route, eyebrow, title, lead, sections, children }: DocsPageProps) {
  const { t } = useTranslation("schematic");

  return (
    <div className="mx-auto grid max-w-5xl gap-x-12 lg:grid-cols-[12rem_minmax(0,44rem)]">
      <nav aria-label={t("docs.onThisPage")} className="hidden lg:block">
        <div className="sticky top-8">
          <p className={LABEL}>{t("docs.onThisPage")}</p>
          <ul className="mt-3 border-s border-line">
            {sections.map((section) => (
              <li key={section.id}>
                {/* The page has a <base href>, so a bare #id would leave it. The router keeps the path. */}
                <Link
                  to={route}
                  hash={section.id}
                  className="-ms-px block border-s border-transparent py-1 ps-3 text-[0.8125rem] text-ink-2 transition-colors hover:border-ink-3 hover:text-ink cursor-pointer"
                >
                  {section.title}
                </Link>
              </li>
            ))}
          </ul>
        </div>
      </nav>
      <article className="min-w-0">
        <header>
          <p className="text-[0.6875rem] leading-4 font-semibold tracking-[0.06em] text-accent uppercase">{eyebrow}</p>
          <h1 tabIndex={-1} className="mt-1.5 text-xl leading-snug font-semibold text-balance text-ink focus:outline-none">{title}</h1>
          <p className="mt-2 text-pretty text-ink-2">{lead}</p>
        </header>
        {children}
      </article>
    </div>
  );
}

interface DocsSectionProps {
  id: string;
  title: string;
  children: ReactNode;
}

export const DocsSection = ({ id, title, children }: DocsSectionProps) => (
  <section id={id} aria-labelledby={`${id}-title`} className="mt-8 scroll-mt-6 border-t border-line pt-6">
    <h2 id={`${id}-title`} className="text-base leading-snug font-semibold text-ink">{title}</h2>
    <div className="mt-3 space-y-3 text-pretty text-ink-2">{children}</div>
  </section>
);

interface DocsTableProps {
  rows: ReadonlyArray<{ key: string; name: ReactNode; value: ReactNode }>;
  // code tells which column is code, set in mono and left to right in every language.
  code: "name" | "value";
}

// DocsTable is a two column table whose first column names the row. On a phone each row stacks.
export const DocsTable = ({ rows, code }: DocsTableProps) => (
  <div className="overflow-hidden rounded-md border border-line bg-surface">
    <table className="w-full">
      <tbody className="divide-y divide-line">
        {rows.map((row) => (
          <tr key={row.key} className="flex flex-col gap-1 px-3 py-2.5 sm:table-row sm:p-0">
            <th
              scope="row"
              dir={code === "name" ? "ltr" : undefined}
              className={
                code === "name"
                  ? "text-start font-mono text-[0.8125rem] font-medium whitespace-nowrap text-ink sm:w-2/5 sm:border-e sm:border-line sm:bg-surface-2 sm:px-3 sm:py-2 sm:align-top"
                  : "text-start text-[0.8125rem] font-medium text-ink sm:w-2/5 sm:border-e sm:border-line sm:bg-surface-2 sm:px-3 sm:py-2 sm:align-top"
              }
            >
              {row.name}
            </th>
            <td dir={code === "value" ? "ltr" : undefined} className={code === "value" ? "font-mono text-[0.8125rem] text-ink-2 sm:px-3 sm:py-2" : "text-ink-2 sm:px-3 sm:py-2"}>
              {row.value}
            </td>
          </tr>
        ))}
      </tbody>
    </table>
  </div>
);

interface ExampleProps {
  label: string;
  code: string;
}

export const Example = ({ label, code }: ExampleProps) => (
  <div>
    <p className="mb-1.5 text-xs text-ink-3">{label}</p>
    <CodeBlock code={code}/>
  </div>
);
