import { StrictMode } from "react";
import { createRoot } from "react-dom/client";
import { CallbackPage } from "./app/callback";
import { ConsoleApp } from "./app/console";
import "./index.css";

const root = document.getElementById("root");
if (!root) {
  throw new Error("root element is missing");
}

createRoot(root).render(
  <StrictMode>{window.location.pathname === "/callback" ? <CallbackPage /> : <ConsoleApp />}</StrictMode>,
);
