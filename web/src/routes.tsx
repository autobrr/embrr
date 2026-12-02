import { createRootRoute, createRoute, createRouter, lazyRouteComponent } from "@tanstack/react-router";

import { Layout } from "@components/layout";
import { CreateSecret } from "@pages/Create";
import { NotFound } from "@pages/NotFound";
import { ViewSecret } from "@pages/View";
import { baseUrl } from "@utils/utils";

// The pages to share and open a secret come with the app. The reading pages load on the way to
// them, or when a link to them is hovered.
const HowItWorks = lazyRouteComponent(() => import("@pages/HowItWorks"), "HowItWorks");
const Cli = lazyRouteComponent(() => import("@pages/Cli"), "Cli");

const rootRoute = createRootRoute({
  component: Layout,
  notFoundComponent: NotFound,
});

const createSecretRoute = createRoute({
  getParentRoute: () => rootRoute,
  path: "/",
  component: CreateSecret,
});

const viewSecretRoute = createRoute({
  getParentRoute: () => rootRoute,
  path: "/s/$id",
  component: ViewSecret,
});

const howItWorksRoute = createRoute({
  getParentRoute: () => rootRoute,
  path: "/how-it-works",
  component: HowItWorks,
});

const cliRoute = createRoute({
  getParentRoute: () => rootRoute,
  path: "/cli",
  component: Cli,
});

const routeTree = rootRoute.addChildren([createSecretRoute, viewSecretRoute, howItWorksRoute, cliRoute]);

export const router = createRouter({
  routeTree,
  basepath: baseUrl(),
  defaultPreload: "intent",
  scrollRestoration: true,
});

declare module "@tanstack/react-router" {
  interface Register {
    router: typeof router;
  }
}
