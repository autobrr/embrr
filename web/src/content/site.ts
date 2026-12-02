export const REPO_URL = "https://github.com/autobrr/embrr";

// NAV is the main navigation, in order. exact keeps "/" from being active on every page.
export const NAV = [
  { to: "/", label: "nav.create", exact: true },
  { to: "/how-it-works", label: "nav.howItWorks", exact: false },
  { to: "/cli", label: "nav.cli", exact: false },
] as const;
