// The demo's server: kipitogether's own, built for WebAssembly (make demo), in a worker so the page stays smooth.
import { answerPage, compile, startServer } from "@kipit-labs/kipitidy/demo-worker";

import program from "./gen/server.bin?url";
import runtime from "./gen/wasm_exec.js?url";

const env = {
  KIPITOGETHER_APP_URL: location.origin,
  KIPITOGETHER_DATA_DIR: "/data",
  KIPITOGETHER_SETUP_TOKEN: "demo",
  KIPITOGETHER_ADMIN_MFA: "false", // the admin pages without a second factor to set up
};
answerPage(startServer({ program: compile(program), runtime, env }).then(([handle]) => handle));
