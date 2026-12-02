import "i18next";

import type about from "./locales/en/about.json";
import type cli from "./locales/en/cli.json";
import type common from "./locales/en/common.json";
import type create from "./locales/en/create.json";
import type view from "./locales/en/view.json";

import type broadsheet from "./locales/en/broadsheet.json";
import type burn from "./locales/en/burn.json";
import type paper from "./locales/en/paper.json";
import type schematic from "./locales/en/schematic.json";
import type tty from "./locales/en/tty.json";

declare module "i18next" {
  interface CustomTypeOptions {
    defaultNS: "common";
    resources: {
      about: typeof about;
      cli: typeof cli;
      common: typeof common;
      create: typeof create;
      view: typeof view;
      broadsheet: typeof broadsheet;
      burn: typeof burn;
      paper: typeof paper;
      schematic: typeof schematic;
      tty: typeof tty;
    };
  }
}
