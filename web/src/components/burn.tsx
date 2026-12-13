import { useLayoutEffect, useRef, useState, type ReactNode } from "react";

const TAU = Math.PI * 2;

// The fire's pace in CSS pixels a second, the seconds it takes to catch, and the longest it may
// need to cross a tall secret, which it speeds up for.
const SPEED = 520;
const CATCH = 0.2;
const LONGEST = 1.3;

// The edge of the hole is a circle that noise holds back in places. Each layer is how many CSS
// pixels it can hold the fire back and the size of its grain: broad lobes, the bites the fire
// takes out of them, and a rough rim.
const LOBES = [30, 84] as const;
const BITES = [20, 36] as const;
const ROUGH = [5, 9] as const;
const HELD = LOBES[0] + BITES[0] + ROUGH[0];

// The hole starts round and grows ragged over this many pixels.
const RAMP = 60;

// Sparks thrown a second by each pixel of burning edge, and the few thrown as the paper catches.
const SPARKS = 0.12;
const FIRST_SPARKS = 14;

// How far the canvas reaches past the cards for the sparks that leave them, in CSS pixels. To the
// sides it takes only the room the page has, since a canvas wider than the page would scroll it.
const ABOVE = 160;
const BELOW = 24;
const BESIDE = 96;

// Paper browns and then burns to soot, the same in either theme.
const BROWN = "#6b3410";
const SOOT = "#150b06";

// The glow of the edge is a stack of wide, faint lines, each [line width, opacity]. A canvas
// shadow would be softer, but blurring one this size on every frame is slow in some browsers.
const GLOW = [[44, 0.04], [24, 0.08], [13, 0.14], [7, 0.24], [4, 0.42]] as const;

const hash = (x: number, y: number) => {
  const s = Math.sin(x * 127.1 + y * 311.7) * 43758.5453;

  return s - Math.floor(s);
};

const ease = (t: number) => t * t * (3 - 2 * t);

// noise is value noise: smooth, between 0 and 1, and the same for the same point.
const noise = (x: number, y: number) => {
  const xi = Math.floor(x);
  const yi = Math.floor(y);
  const u = ease(x - xi);
  const v = ease(y - yi);
  const a = hash(xi, yi);
  const b = hash(xi + 1, yi);
  const c = hash(xi, yi + 1);
  const d = hash(xi + 1, yi + 1);

  return a + (b - a) * u + (c - a) * v + (a - b - c + d) * u * v;
};

interface Spark {
  x: number;
  y: number;
  vx: number;
  vy: number;
  age: number;
  life: number;
  size: number;
  sway: number;
}

// burn runs the fire once, calls done when it is out, and returns how to put it out early. sheet
// lies over under and shares its top left corner, and canvas has the same positioned parent as
// sheet.
const burn = (sheet: HTMLElement, under: HTMLElement, canvas: HTMLCanvasElement, done: () => void): (() => void) => {
  const ctx = canvas.getContext("2d");
  if (!ctx) {
    throw new Error("no 2d canvas");
  }

  const box = sheet.getBoundingClientRect();
  const page = document.documentElement.getBoundingClientRect();
  const from = sheet.querySelector("[data-burn-from]")?.getBoundingClientRect() ?? box;
  const ox = from.left + from.width / 2 - box.left;
  const oy = from.top + from.height / 2 - box.top;

  const tokens = getComputedStyle(canvas);
  const flame = tokens.getPropertyValue("--flame").trim();
  const hot = tokens.getPropertyValue("--flame-hot").trim();
  const corner = parseFloat(getComputedStyle(sheet.firstElementChild ?? sheet).borderTopLeftRadius) || 0;

  // What the heat does to the paper ahead of the fire, widest first: line width, colour, opacity.
  // The lines follow the edge, and only their half on the paper is drawn.
  const scorch = [
    [44, flame, 0.06],
    [28, BROWN, 0.14],
    [14, BROWN, 0.3],
    [7, SOOT, 0.55],
    [2.5, SOOT, 0.95],
  ] as const;

  // A spark's glow is a soft dot, drawn once and stamped under every spark.
  const glow = document.createElement("canvas");
  glow.width = glow.height = 64;
  const dot = glow.getContext("2d");
  if (dot) {
    const fade = dot.createRadialGradient(32, 32, 0, 32, 32, 32);
    fade.addColorStop(0, "rgb(0 0 0 / 1)");
    fade.addColorStop(0.4, "rgb(0 0 0 / 0.3)");
    fade.addColorStop(1, "rgb(0 0 0 / 0)");
    dot.fillStyle = flame;
    dot.fillRect(0, 0, 64, 64);
    dot.globalCompositeOperation = "destination-in";
    dot.fillStyle = fade;
    dot.fillRect(0, 0, 64, 64);
  }

  const dpr = Math.min(window.devicePixelRatio || 1, 2);
  const left = Math.min(BESIDE, Math.max(0, box.left - page.left));
  const right = Math.min(BESIDE, Math.max(0, page.right - box.right));
  canvas.style.left = `${-left}px`;
  canvas.style.top = `${-ABOVE}px`;

  // The secret can grow while the paper burns, when a picture in it loads, so every frame measures.
  const measure = () => {
    const width = sheet.offsetWidth;
    const height = Math.max(sheet.offsetHeight, under.offsetHeight);
    const w = Math.round((width + left + right) * dpr);
    const h = Math.round((height + ABOVE + BELOW) * dpr);

    if (canvas.width !== w || canvas.height !== h) {
      canvas.width = w;
      canvas.height = h;
      canvas.style.width = `${w / dpr}px`;
      canvas.style.height = `${h / dpr}px`;
    }

    return { width, height };
  };

  // reach is the radius at which nothing is left to burn.
  const reach = (width: number, height: number) => Math.hypot(Math.max(ox, width - ox), Math.max(oy, height - oy)) + HELD;

  const first = measure();
  const speed = Math.max(SPEED, reach(first.width, first.height) / LONGEST);
  const seed = Math.random() * 1000;

  const layer = (x: number, y: number, grain: number) => noise(seed + x / grain, y / grain - seed);

  // held is how far behind the fire is at a point. The bites are folded noise, which has creases.
  // The fire eats round bays between the creases and leaves the paper in points, the way a burnt
  // edge looks.
  const held = (x: number, y: number, distance: number) => {
    const lobes = LOBES[0] * layer(x, y, LOBES[1]);
    const bites = BITES[0] * (1 - Math.abs(2 * layer(x, y, BITES[1]) - 1));
    const rough = ROUGH[0] * layer(x, y, ROUGH[1]);

    return (lobes + bites + rough) * Math.min(1, distance / RAMP);
  };

  const sparks: Spark[] = [];
  let burning = true;
  let time = 0;
  let last = performance.now();
  let owed = 0;
  let raf = 0;

  const draw = (now: number) => {
    const dt = Math.min((now - last) / 1000, 0.05);
    last = now;
    time += dt;

    const { width, height } = measure();
    ctx.setTransform(dpr, 0, 0, dpr, left * dpr, ABOVE * dpr);
    ctx.clearRect(-left, -ABOVE, canvas.width / dpr, canvas.height / dpr);

    const radius = speed * time * time / (time + CATCH);

    if (burning && radius >= reach(width, height)) {
      burning = false;
      under.style.clipPath = "";
      sheet.style.visibility = "hidden";
    }

    if (burning) {
      // A point has burned once its distance from the start, plus how far the fire is held back
      // there, is under the radius, so the hole only ever grows. The edge is traced along lines
      // out from the start. Their number only ever doubles, so a point of the edge stays on its
      // line instead of sliding along the edge from frame to frame.
      const count = Math.min(512, 2 ** Math.ceil(Math.log2(Math.max(16, TAU * radius / 4))));
      const xs: number[] = [];
      const ys: number[] = [];
      const aglow = new Path2D();
      const white = new Path2D();
      let d = "";
      let inside = 0;

      for (let i = 0; i < count; i++) {
        const cos = Math.cos(TAU * i / count);
        const sin = Math.sin(TAU * i / count);
        const burned = (r: number) => r + held(ox + r * cos, oy + r * sin, r) < radius;
        let lo = Math.max(0, radius - HELD);
        const x = ox + lo * cos;
        const y = oy + lo * sin;

        // Past the cards there is nothing to see, and no need to look for the edge.
        if (x >= 0 && x <= width && y >= 0 && y <= height) {
          inside++;

          // The edge is the first point on the line that has not burned. Paper that is still
          // whole behind it hides whatever has burned further out.
          let hi = lo + 3;
          while (burned(hi)) {
            lo = hi;
            hi += 3;
          }

          for (let step = 0; step < 4; step++) {
            const mid = (lo + hi) / 2;
            if (burned(mid)) {
              lo = mid;
            } else {
              hi = mid;
            }
          }
        }

        xs.push(ox + lo * cos);
        ys.push(oy + lo * sin);
        d += `${i === 0 ? "M" : "L"}${xs[i].toFixed(1)} ${ys[i].toFixed(1)}`;
      }

      d += "Z";

      // The paper shows outside the hole and what is under it shows inside. A clip path also
      // clips clicks, so nothing that cannot be seen yet can be pressed.
      sheet.style.clipPath = `path(evenodd, "M-9999 -9999H9999V9999H-9999Z${d}")`;
      under.style.clipPath = `path("${d}")`;

      // Stretches of the edge glow and others only smoulder, and the glow wanders along it.
      for (let i = 0; i < count; i++) {
        const next = (i + 1) % count;
        const heat = noise(seed + Math.cos(TAU * i / count) * 5, Math.sin(TAU * i / count) * 5 + time * 1.6);

        if (heat > 0.39) {
          aglow.moveTo(xs[i], ys[i]);
          aglow.lineTo(xs[next], ys[next]);
        }

        if (heat > 0.59) {
          white.moveTo(xs[i], ys[i]);
          white.lineTo(xs[next], ys[next]);
        }
      }

      const hole = new Path2D(d);
      const paper = new Path2D();
      paper.roundRect(0, 0, width, sheet.offsetHeight, corner);
      const cards = new Path2D();
      cards.roundRect(0, 0, width, height, corner);

      ctx.lineJoin = "round";
      ctx.lineCap = "round";

      ctx.save();
      ctx.clip(paper);
      ctx.clip(new Path2D(`M-9999 -9999H9999V9999H-9999Z${d}`), "evenodd");
      for (const [lineWidth, colour, alpha] of scorch) {
        ctx.lineWidth = lineWidth;
        ctx.strokeStyle = colour;
        ctx.globalAlpha = alpha;
        ctx.stroke(hole);
      }
      ctx.restore();

      // Where the secret is taller than the paper the edge goes on below it, so the secret is
      // uncovered the same way all the way down.
      ctx.save();
      ctx.clip(cards);
      ctx.strokeStyle = flame;
      ctx.lineWidth = 2;
      ctx.globalAlpha = 0.55;
      ctx.stroke(hole);
      for (const [lineWidth, alpha] of GLOW) {
        ctx.lineWidth = lineWidth;
        ctx.globalAlpha = alpha;
        ctx.stroke(aglow);
      }
      ctx.globalAlpha = 1;
      ctx.lineWidth = 3;
      ctx.stroke(aglow);
      ctx.strokeStyle = hot;
      ctx.lineWidth = 1.5;
      ctx.stroke(white);
      ctx.restore();

      // The first flash lights the button, then fades as the edge travels outwards.
      if (time < CATCH * 2) {
        const progress = time / (CATCH * 2);
        const size = 68 + 140 * progress;
        ctx.save();
        ctx.globalCompositeOperation = "lighter";
        ctx.globalAlpha = Math.sin(Math.PI * progress) * (1 - progress);
        ctx.drawImage(glow, ox - size, oy - size, size * 2, size * 2);
        ctx.restore();
      }

      // Emit the initial burst over the ignition, while the hole is still small.
      owed += FIRST_SPARKS * (Math.min(1, time / CATCH) - Math.min(1, (time - dt) / CATCH));
      for (owed += dt * SPARKS * TAU * radius * inside / count; owed >= 1; owed--) {
        const i = Math.floor(Math.random() * count);
        if (xs[i] < 0 || xs[i] > width || ys[i] < 0 || ys[i] > height) {
          continue;
        }

        const away = Math.hypot(xs[i] - ox, ys[i] - oy) || 1;
        const kick = time < CATCH ? 220 : 35;
        sparks.push({
          x: xs[i],
          y: ys[i],
          vx: (xs[i] - ox) / away * kick + (Math.random() - 0.5) * 120,
          vy: (ys[i] - oy) / away * kick - 90 - Math.random() * 190,
          age: 0,
          life: 0.45 + Math.random() * 0.65,
          size: 1 + Math.random() * Math.random() * 1.8,
          sway: Math.random() * TAU,
        });
      }
    }

    // Sparks rise on the hot air, flutter, and cool from yellow to orange as they fade.
    ctx.lineCap = "round";
    for (let i = sparks.length - 1; i >= 0; i--) {
      const s = sparks[i];
      s.age += dt;

      if (s.age >= s.life) {
        sparks.splice(i, 1);
        continue;
      }

      s.vx += Math.sin(s.sway + s.age * 9) * 260 * dt;
      s.vy -= 60 * dt;
      s.vx *= 1 - 1.4 * dt;
      s.vy *= 1 - 1.4 * dt;
      s.x += s.vx * dt;
      s.y += s.vy * dt;

      const warmth = 1 - s.age / s.life;
      const alpha = Math.min(1, warmth * 2);
      const halo = s.size * 7;
      const streak = new Path2D();
      streak.moveTo(s.x, s.y);
      streak.lineTo(s.x - s.vx * 0.025, s.y - s.vy * 0.025);

      // The glow is added as light, so it shows on the dark theme and not on white paper.
      ctx.globalCompositeOperation = "lighter";
      ctx.globalAlpha = alpha * 0.5;
      ctx.drawImage(glow, s.x - halo, s.y - halo, halo * 2, halo * 2);
      ctx.globalCompositeOperation = "source-over";

      // A spark is a short streak the way it flies, with a hot core while it is young.
      ctx.globalAlpha = alpha;
      ctx.strokeStyle = flame;
      ctx.lineWidth = s.size * (0.6 + 0.4 * warmth);
      ctx.stroke(streak);

      if (warmth > 0.45) {
        ctx.strokeStyle = hot;
        ctx.lineWidth *= 0.5;
        ctx.stroke(streak);
      }
    }

    return burning || sparks.length > 0;
  };

  const frame = (now: number) => {
    let more = false;

    try {
      more = draw(now);
    } catch (err) {
      console.error(err);
    }

    if (more) {
      raf = requestAnimationFrame(frame);
    } else {
      done();
    }
  };

  // The first frame is drawn here and now, so the paper is in place before the browser paints.
  frame(last);

  return () => {
    cancelAnimationFrame(raf);
    under.style.clipPath = "";
  };
};

interface BurnThroughProps {
  // paper is what burns, the screen that was there a moment ago. It lies over the children, and
  // the fire starts at its element marked data-burn-from.
  paper: ReactNode;
  children: ReactNode;
}

// BurnThrough shows its children through a hole that burns outward through the paper over them.
// A glowing edge eats the paper and throws sparks. Once the paper is gone only the children are
// left in the page.
//
// The children may be all that is left of a secret, so the fire is never allowed to take the
// page down. Whatever goes wrong in it, the paper is dropped and the children show.
export function BurnThrough({ paper, children }: BurnThroughProps) {
  // The stylesheet cuts CSS animations short under reduced motion. This one is drawn by script,
  // so it is left out instead.
  const [burning, setBurning] = useState(() => !window.matchMedia("(prefers-reduced-motion: reduce)").matches);
  const under = useRef<HTMLDivElement>(null);
  const sheet = useRef<HTMLDivElement>(null);
  const canvas = useRef<HTMLCanvasElement>(null);

  // A layout effect, so the children are never painted without the paper over them.
  useLayoutEffect(() => {
    if (!burning || !under.current || !sheet.current || !canvas.current) {
      return;
    }

    try {
      return burn(sheet.current, under.current, canvas.current, () => setBurning(false));
    } catch (err) {
      console.error(err);
      under.current.style.clipPath = "";
      setBurning(false);
    }
  }, [burning]);

  return (
    <div className="relative">
      <div ref={under}>{children}</div>
      {burning && (
        <>
          <div ref={sheet} inert aria-hidden="true" className="absolute inset-x-0 top-0">{paper}</div>
          <canvas ref={canvas} aria-hidden="true" className="pointer-events-none absolute"/>
        </>
      )}
    </div>
  );
}
