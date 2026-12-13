import { memo } from "react";

const strands = Array.from({ length: 60 }, (_, i) => {
  const t = i / 60;

  return `M-20 ${145 + 230 * t} C220 ${510 - 40 * t} 270 ${90 + t * 170} 600 300 S1050 ${660 - t * 400} 1460 ${110 + 270 * t}`;
});

// Keep the glow on a static layer so drifting sparks never repaint the blurred paths.
export const Afterglow = memo(function Afterglow() {
  return (
    <div className="afterglow" aria-hidden="true">
      <svg className="trails" viewBox="0 0 1440 600" preserveAspectRatio="none" fill="none">
        {strands.map((d, i) => (
          <path key={d} d={d} stroke="currentColor" strokeWidth={i % 9 === 0 ? 1.4 : 0.6} opacity={0.24 + i / 140}/>
        ))}
      </svg>
      {[0, 1, 2].map((layer) => (
        <svg key={layer} className="sparks" viewBox="0 0 1440 600" preserveAspectRatio="none" fill="currentColor">
          {Array.from({ length: 48 }, (_, index) => {
            const i = index * 3 + layer;

            return (
              <circle key={i} cx={(i * 911) % 1440} cy={40 + (i * i * 271) % 510} r={0.65 + i % 4 * 0.38} opacity={0.28 + i % 7 / 12}/>
            );
          })}
        </svg>
      ))}
    </div>
  );
});
