// Whether this device has ever had a site. First run is this flag, not the site list: removing the
// last site, or relaunching with none, must not send the user back to the add-site page.

const ONBOARDED_KEY = "omasiv.onboarded";

export function readOnboarded(): boolean {
  try {
    return localStorage.getItem(ONBOARDED_KEY) === "yes";
  } catch {
    return false;
  }
}

export function markOnboarded(): void {
  try {
    localStorage.setItem(ONBOARDED_KEY, "yes");
  } catch {
    // Without storage the flag lasts until reload; the account check still keeps the user out of onboarding.
  }
}
