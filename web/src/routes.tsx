import { createRootRoute, createRoute, createRouter } from "@tanstack/react-router";

import { CreateSecret } from "@pages/Create";
import { Cli, HowItWorks, NotFound, Root } from "@pages/Root";
import { ViewSecret } from "@pages/View";
import { baseUrl } from "@utils/utils";

const rootRoute = createRootRoute({
  component: Root,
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
