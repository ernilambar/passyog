import { call, isMyGo, onPreferences, preferences } from "mygo-runtime";

const STORAGE_KEY = "passyog.settings.v1";

const defaults = {
  length: 20,
  lowercase: true,
  uppercase: true,
  digits: true,
  symbols: true,
  noLookalikes: true,
  requireEach: true,
};

const typeKeys = ["lowercase", "uppercase", "digits", "symbols"];

const el = {
  password: document.querySelector("#password"),
  notice: document.querySelector("#notice"),
  strength: document.querySelector(".strength"),
  strengthLabel: document.querySelector("#strength-label"),
  entropy: document.querySelector("#entropy"),
  length: document.querySelector("#length"),
  lengthValue: document.querySelector("#length-value"),
  copy: document.querySelector("#copy"),
  copyLabel: document.querySelector("#copy-label"),
  regenerate: document.querySelector("#regenerate"),
  lowercase: document.querySelector("#lowercase"),
  uppercase: document.querySelector("#uppercase"),
  digits: document.querySelector("#digits"),
  symbols: document.querySelector("#symbols"),
  noLookalikes: document.querySelector("#no-lookalikes"),
  requireEach: document.querySelector("#require-each"),
};

let settings = loadSettings();
let password = "";
let latestRequest = 0;
let copyResetTimer = 0;
let generateTimer = 0;

function loadSettings() {
  const loaded = { ...defaults };
  let saved = null;
  try {
    saved = JSON.parse(localStorage.getItem(STORAGE_KEY) ?? "null");
  } catch {
    saved = null;
  }
  if (!saved || typeof saved !== "object") return loaded;

  if (typeof saved.length === "number") {
    loaded.length = clampLength(saved.length);
  }
  for (const key of [...typeKeys, "noLookalikes", "requireEach"]) {
    if (typeof saved[key] === "boolean") loaded[key] = saved[key];
  }
  return loaded;
}

function saveSettings() {
  try {
    localStorage.setItem(STORAGE_KEY, JSON.stringify(settings));
  } catch {
    // Settings are a convenience, not a requirement.
  }
}

function clampLength(value) {
  return Math.min(128, Math.max(4, Math.round(value)));
}

function syncControls() {
  el.length.value = String(settings.length);
  el.lengthValue.textContent = String(settings.length);
  updateLengthFill();
  for (const key of [...typeKeys, "noLookalikes", "requireEach"]) {
    el[key].checked = settings[key];
  }
}

function readControls() {
  settings.length = clampLength(Number(el.length.value));
  el.lengthValue.textContent = String(settings.length);
  updateLengthFill();
  for (const key of [...typeKeys, "noLookalikes", "requireEach"]) {
    settings[key] = el[key].checked;
  }
  saveSettings();
}

function updateLengthFill() {
  const percent = ((settings.length - 4) / (128 - 4)) * 100;
  el.length.style.setProperty("--fill", `${percent}%`);
}

function hasCharacterType() {
  return typeKeys.some((key) => settings[key]);
}

function showNotice(message) {
  el.notice.textContent = message;
  el.notice.hidden = !message;
}

function clearPassword() {
  password = "";
  el.password.textContent = "—";
  el.copy.disabled = true;
  el.strength.dataset.level = "0";
  el.strengthLabel.textContent = "—";
  el.entropy.textContent = "—";
}

function render(result) {
  password = result.value;
  el.password.textContent = result.value;
  el.copy.disabled = false;

  const bits = Math.round(result.entropy);
  const { level, label } = strengthOf(bits);
  el.strength.dataset.level = String(level);
  el.strengthLabel.textContent = label;
  el.entropy.textContent = `${bits} bits`;
}

function strengthOf(bits) {
  if (bits < 40) return { level: 1, label: "Weak" };
  if (bits < 60) return { level: 2, label: "Fair" };
  if (bits < 90) return { level: 3, label: "Strong" };
  return { level: 4, label: "Excellent" };
}

async function generate() {
  clearTimeout(generateTimer);

  if (!hasCharacterType()) {
    clearPassword();
    showNotice("Select at least one character type.");
    return;
  }
  if (!isMyGo()) {
    clearPassword();
    showNotice("Passwords come from the Go backend: open this page in the Passyog app.");
    return;
  }

  const request = ++latestRequest;
  try {
    const result = await call("Passwords.Generate", settings);
    if (request !== latestRequest) return;
    showNotice("");
    render(result);
  } catch (err) {
    if (request !== latestRequest) return;
    clearPassword();
    showNotice(err instanceof Error ? err.message : "Could not generate a password.");
  }
}

function scheduleGenerate() {
  clearTimeout(generateTimer);
  generateTimer = setTimeout(generate, 120);
}

async function copyPassword() {
  if (!password) return;

  let copied = false;
  if (isMyGo()) {
    try {
      await call("Passwords.Copy", password);
      copied = true;
    } catch {
      copied = false;
    }
  }
  if (!copied) {
    try {
      await navigator.clipboard.writeText(password);
      copied = true;
    } catch {
      showNotice("Could not copy the password.");
      return;
    }
  }

  showNotice("");
  flashCopied();
}

function flashCopied() {
  el.copyLabel.textContent = "Copied";
  el.copy.classList.add("copied");
  clearTimeout(copyResetTimer);
  copyResetTimer = setTimeout(() => {
    el.copyLabel.textContent = "Copy";
    el.copy.classList.remove("copied");
  }, 1600);
}

function selectPassword() {
  if (!password) return;
  const range = document.createRange();
  range.selectNodeContents(el.password);
  const selection = getSelection();
  selection.removeAllRanges();
  selection.addRange(range);
}

el.length.addEventListener("input", () => {
  readControls();
  scheduleGenerate();
});

for (const key of [...typeKeys, "noLookalikes", "requireEach"]) {
  el[key].addEventListener("change", () => {
    readControls();
    generate();
  });
}

el.copy.addEventListener("click", copyPassword);
el.regenerate.addEventListener("click", generate);
el.password.addEventListener("click", selectPassword);

document.addEventListener("keydown", (event) => {
  const target = event.target;
  const interactive = target instanceof Element && target.closest("input, textarea, select, button");

  if (event.metaKey && event.key.toLowerCase() === "r") {
    event.preventDefault();
    generate();
    return;
  }
  if (event.metaKey && event.key.toLowerCase() === "c" && !interactive) {
    const selection = getSelection();
    if (!selection || selection.isCollapsed) {
      event.preventDefault();
      copyPassword();
    }
    return;
  }
  if (event.key === " " && !interactive) {
    event.preventDefault();
    generate();
  }
});

try {
  const applyPreferences = (prefs) => {
    if (prefs.accent) {
      document.documentElement.style.setProperty("--accent", prefs.accent);
    }
  };
  applyPreferences(preferences());
  onPreferences(applyPreferences);
} catch {
  // A plain browser has no desktop preferences; the CSS fallback applies.
}

syncControls();
generate();
