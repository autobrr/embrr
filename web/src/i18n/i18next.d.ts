import "i18next";

import type about from "./locales/en/about.json";
import type cli from "./locales/en/cli.json";
import type common from "./locales/en/common.json";
import type create from "./locales/en/create.json";
import type view from "./locales/en/view.json";

declare module "i18next" {
  interface CustomTypeOptions {
    defaultNS: "common";
    resources: {
      about: typeof about;
      cli: typeof cli;
      common: typeof common;
      create: typeof create;
      view: typeof view;
    };
  }
}
