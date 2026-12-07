// An account's moderation state, as the realm's GetJsonModerationState gives it, and the messages for its refusals.
// Pure: no React Native import.
import { format } from "date-fns";
import { reasonLabel } from "./reasons.ts";

export type ModerationState = {
  accepted: boolean;
  termsEnabled: boolean;
  banned: boolean;
  banPermanent: boolean;
  /** RFC3339 UTC, "" if not banned or permanent. */
  banUntil: string;
  banReason: string;
  blocks: string[];
  muted: string[];
  /** `content:<userPostsAddr>/<threadID>/<postID>` or `account:<bech32>`. */
  reported: string[];
  accountHidden: boolean;
};

export const parseModerationState = (json: any): ModerationState => ({
  accepted: !!json?.accepted,
  termsEnabled: !!json?.terms_enabled,
  banned: !!json?.banned,
  banPermanent: !!json?.ban_permanent,
  banUntil: json?.ban_until ?? "",
  banReason: json?.ban_reason ?? "",
  blocks: Array.isArray(json?.blocks) ? json.blocks : [],
  muted: Array.isArray(json?.muted) ? json.muted : [],
  reported: Array.isArray(json?.reported) ? json.reported : [],
  accountHidden: !!json?.account_hidden,
});

export const mustAcceptTerms = (s: ModerationState): boolean => s.termsEnabled && !s.accepted;

type Ban = { permanent: boolean; until?: Date; reason: string };

export const activeBan = (s: ModerationState, now: Date): Ban | undefined => {
  if (!s.banned) {
    return undefined;
  }
  if (s.banPermanent) {
    return { permanent: true, reason: s.banReason };
  }
  const until = new Date(s.banUntil);
  if (Number.isNaN(until.getTime()) || now.getTime() >= until.getTime()) {
    return undefined;
  }
  return { permanent: false, until, reason: s.banReason };
};

const formatUntil = (until: Date): string => format(until, "MMM d, yyyy, HH:mm");

export const banMessage = (ban: Ban): string => {
  const reason = ban.reason ? ` Reason: ${reasonLabel(ban.reason)}.` : "";
  if (ban.permanent || !ban.until) {
    return `Your account is banned permanently.${reason}`;
  }
  return `Your account is banned until ${formatUntil(ban.until)}.${reason}`;
};

/** The user-facing text for a moderation refusal found anywhere in a chain or demo message, or undefined. */
export const describeRefusal = (message: string): string | undefined => {
  if (message.includes("terms of use not accepted")) {
    return "You need to accept the terms of use first.";
  }
  const until = message.match(/banned until (\d{4}-\d\d-\d\dT[\d:.]+(?:Z|[+-]\d\d:\d\d))/);
  if (until) {
    const d = new Date(until[1]);
    return Number.isNaN(d.getTime())
      ? "Your account is banned."
      : `Your account is banned until ${formatUntil(d)}.`;
  }
  if (message.includes("banned permanently")) {
    return "Your account is banned permanently.";
  }
  if (message.includes("blocked by the author")) {
    return "The author has blocked you.";
  }
  if (message.includes("post is hidden")) {
    return "This post was hidden by moderation.";
  }
  if (message.includes("account is hidden")) {
    return "This account was hidden by moderation.";
  }
  const lib = message.match(/moderation: ([^\n]+)/);
  if (lib) {
    const t = lib[1].trim().replace(/\.+$/, "");
    return t.charAt(0).toUpperCase() + t.slice(1) + ".";
  }
  return undefined;
};
