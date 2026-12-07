import { execFileSync, spawn } from "node:child_process";
import { networkInterfaces } from "node:os";
import { fileURLToPath } from "node:url";

function findHost() {
  if (process.env.LAN_HOST) return process.env.LAN_HOST;
  const nets = networkInterfaces();
  const names = ["en0", ...Object.keys(nets).filter((n) => n !== "en0")];
  for (const name of names) {
    const hit = (nets[name] ?? []).find((n) => n.family === "IPv4" && !n.internal);
    if (hit) return hit.address;
  }
  return undefined;
}

const ip = findHost();
if (!ip) {
  console.error("No LAN IPv4 address found. Connect to Wi-Fi or set LAN_HOST=<ip>.");
  process.exit(1);
}

execFileSync(process.execPath, [fileURLToPath(new URL("./copy-zxing-wasm.mjs", import.meta.url))], {
  stdio: "inherit",
});

const child = spawn("pnpm", ["exec", "next", "dev", "-p", "3001", "-H", ip, "--experimental-https"], {
  stdio: "inherit",
  env: {
    ...process.env,
    NEXT_PUBLIC_API_BASE_URL: "/",
    API_PROXY_TARGET: process.env.API_PROXY_TARGET ?? "http://localhost:8080",
    AUTH_URL: `https://${ip}:3001`,
  },
});

for (const signal of ["SIGINT", "SIGTERM"]) {
  process.on(signal, () => child.kill(signal));
}
child.on("exit", (code, signal) => process.exit(code ?? (signal ? 1 : 0)));
