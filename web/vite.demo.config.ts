import { demo } from "@kipit-labs/kipitidy/demo-vite";
import { mergeConfig } from "vite";

import app from "./vite.config";

export default mergeConfig(app, {
  plugins: [demo({ id: "kipitogether", icon: "/icon.svg", light: { ink: "#0a0a0a", bar: "#26262b" }, dark: { ink: "#fafafa", bar: "#e5e5ea" } })],
});
