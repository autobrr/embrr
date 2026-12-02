import React from "react";
import ReactDOM from "react-dom/client";
import { RouterProvider } from "@tanstack/react-router";

import { designReady } from "./designs/store";
import { i18nReady } from "./i18n";
import "./utils/theme";
import "./index.css";
import { router } from "./routes";

await Promise.all([i18nReady, designReady]);

ReactDOM.createRoot(document.getElementById("app") as HTMLElement).render(
  <React.StrictMode>
    <RouterProvider router={router}/>
  </React.StrictMode>
);
