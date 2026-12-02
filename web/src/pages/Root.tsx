import { useState } from "react";
import { createPortal } from "react-dom";
import { Outlet } from "@tanstack/react-router";

import { DesignSwitcher } from "@designs/DesignSwitcher";
import { DESIGN_NAMES } from "@designs/registry";
import { useDesign } from "@designs/store";

const newHost = () => {
  const host = document.createElement("div");
  host.className = "contents";

  return host;
};

// Root puts the page inside the layout of the design in use. The page renders into an element of
// its own that the layout only holds, so swapping the design around it keeps the page mounted, and
// with it a typed secret or a revealed one. With one design left this is <Layout><Outlet/></Layout>.
export function Root() {
  const design = useDesign();
  const [host] = useState(newHost);

  return (
    <>
      <design.Layout>
        <PageSlot host={host}/>
      </design.Layout>
      {createPortal(<Outlet/>, host)}
      {DESIGN_NAMES.length > 1 && <DesignSwitcher/>}
    </>
  );
}

interface PageSlotProps {
  host: HTMLElement;
}

const PageSlot = ({ host }: PageSlotProps) => (
  <div
    className="contents"
    ref={(slot) => {
      slot?.appendChild(host);
    }}
  />
);

export function NotFound() {
  const design = useDesign();

  return <design.NotFound/>;
}

export function HowItWorks() {
  const design = useDesign();

  return <design.HowItWorks/>;
}

export function Cli() {
  const design = useDesign();

  return <design.Cli/>;
}
