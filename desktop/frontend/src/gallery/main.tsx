import React from "react";
import ReactDOM from "react-dom/client";
import "@omasiv/app/src/styles/base.css";
import "@omasiv/components/src/styles/components.css";
import { Gallery } from "./Gallery";

ReactDOM.createRoot(document.getElementById("root") as HTMLElement).render(
  <React.StrictMode>
    <Gallery />
  </React.StrictMode>,
);
