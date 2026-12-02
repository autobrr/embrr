import type { Design } from "@designs/types";

import { Cli } from "./Cli";
import { Compose, Sealed } from "./Create";
import { HowItWorks } from "./HowItWorks";
import { Layout } from "./Layout";
import { NotFound } from "./NotFound";
import { View } from "./View";

export const design: Design = { Layout, Compose, Sealed, View, HowItWorks, Cli, NotFound };
