import { classNames } from "@utils/utils";

// FLAME and CORE draw the ember mark on a 24 unit square; public/favicon.svg uses the same paths.
const FLAME = "M12 2.5c.7 3 2.5 4.8 4.3 6.6 1.8 1.8 3.2 3.9 3.2 6.5 0 4.1-3.4 6.4-7.5 6.4s-7.5-2.3-7.5-6.4c0-2.3 1-4.2 2.5-5.7.3 1.7 1.1 2.9 2.4 3.5C9.1 10.6 9.9 6.4 12 2.5Z";
const CORE = "M12 12.8c1.1 1.3 2.7 2.4 2.7 4.4 0 1.6-1.2 2.8-2.7 2.8s-2.7-1.2-2.7-2.8c0-1.5.9-2.6 2.7-4.4Z";

interface EmberMarkProps {
  className?: string;
}

export const EmberMark = ({ className }: EmberMarkProps) => (
  <svg viewBox="0 0 24 24" className={className} aria-hidden="true" focusable="false">
    <path d={FLAME} className="fill-ember-strong"/>
    <path d={CORE} className="fill-amber-200 dark:fill-amber-100"/>
  </svg>
);

interface WordmarkProps {
  className?: string;
}

export const Wordmark = ({ className }: WordmarkProps) => (
  <span className={classNames("wordmark inline-flex items-center gap-1", className)} dir="ltr">
    <EmberMark className="h-10 w-9"/>
    <span className="text-[29px] font-bold tracking-[-0.06em] text-ink">embrr</span>
  </span>
);

interface BurnMarkProps {
  burning: boolean;
  className?: string;
}

// BurnMark is the moment a secret is read: the ember flares, goes out and leaves its cold outline.
// Under reduced motion the animations end at once, so only the outline shows.
export const BurnMark = ({ burning, className }: BurnMarkProps) => (
  <svg viewBox="0 0 24 24" className={className} aria-hidden="true" focusable="false">
    <g className={burning ? "burn-ash" : undefined}>
      <path d={FLAME} className="fill-none stroke-ash" strokeWidth="1.4" strokeLinejoin="round"/>
      <path d="M8.5 22.6h7" className="stroke-ash" strokeWidth="1.4" strokeLinecap="round"/>
    </g>
    {burning && (
      <>
        <g className="burn-flame">
          <path d={FLAME} className="fill-ember-strong"/>
          <path d={CORE} className="fill-amber-200 dark:fill-amber-100"/>
        </g>
        <circle cx="7.5" cy="8" r="0.8" className="burn-spark fill-ember [animation-delay:0.6s]"/>
        <circle cx="16" cy="6.5" r="0.7" className="burn-spark fill-ember [animation-delay:0.9s]"/>
        <circle cx="12.5" cy="3.5" r="0.6" className="burn-spark fill-ember [animation-delay:1.2s]"/>
      </>
    )}
  </svg>
);
