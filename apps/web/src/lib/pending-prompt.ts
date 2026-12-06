/**
 * A prompt typed on the landing page before signing in. It survives the
 * signup/login round trip in sessionStorage and the dashboard starts it.
 */
const KEY = "forgeflow:pending-prompt";

export function savePendingPrompt(prompt: string) {
  try {
    window.sessionStorage.setItem(KEY, prompt);
  } catch {
    // Storage can be unavailable (private mode); the prompt is just not kept.
  }
}

export function takePendingPrompt() {
  try {
    const prompt = window.sessionStorage.getItem(KEY);
    window.sessionStorage.removeItem(KEY);
    return prompt?.trim() || null;
  } catch {
    return null;
  }
}

export function peekPendingPrompt() {
  try {
    return window.sessionStorage.getItem(KEY)?.trim() || null;
  } catch {
    return null;
  }
}
