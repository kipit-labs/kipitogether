// The demo's server: kipitrip's own, built for WebAssembly (make demo), in a worker so the page stays smooth.
import { answerPage, compile, startServer } from "@kipit-labs/kipitidy/demo-worker";

import program from "./gen/server.bin?url";
import runtime from "./gen/wasm_exec.js?url";

const env = {
  KIPITRIP_APP_URL: location.origin,
  KIPITRIP_DATA_DIR: "/data",
  KIPITRIP_SETUP_TOKEN: "demo",
  KIPITRIP_ADMIN_MFA: "false", // the admin pages without a second factor to set up
};
answerPage(startServer({ program: compile(program), runtime, env }).then(([handle]) => handle));
