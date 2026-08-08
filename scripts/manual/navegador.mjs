import { accessSync, constants } from 'node:fs';
import process from 'node:process';
import { chromium } from 'playwright';


function available(filename) {
  if (!filename) return false;
  try {
    accessSync(filename, constants.X_OK);
    return true;
  } catch {
    return false;
  }
}


export function launchChromium() {
  const bundled = chromium.executablePath();
  const executablePath = [
    process.env.PLAYWRIGHT_CHROMIUM_EXECUTABLE,
    process.env.CHROMIUM_PATH,
    bundled,
    '/usr/bin/chromium',
    '/usr/bin/chromium-browser',
    '/usr/bin/google-chrome',
    '/usr/bin/google-chrome-stable',
  ].find(available);
  if (!executablePath) {
    throw new Error('No hay Chromium disponible. Ejecuta: make manual-browser-install');
  }
  return chromium.launch({ headless: true, executablePath });
}
