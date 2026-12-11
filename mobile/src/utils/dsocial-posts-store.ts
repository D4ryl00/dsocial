import { useSyncExternalStore } from "react";
import { jsonStore } from "./json-store";

/**
 * The "Posts from dSocial" switch: whether the home feed shows the editorial account's posts. Per device, for every
 * account on it; on until turned off.
 */
type Stored = { show?: boolean };

const store = jsonStore<Stored>("dsocial-posts.json");

let show: boolean | undefined;
const listeners = new Set<() => void>();

export const getShowDsocialPosts = (): boolean => (show ??= store.read().show ?? true);

export const setShowDsocialPosts = (value: boolean): void => {
  show = value;
  store.write({ show: value });
  listeners.forEach((listener) => listener());
};

const subscribe = (listener: () => void) => {
  listeners.add(listener);
  return () => {
    listeners.delete(listener);
  };
};

export const useShowDsocialPosts = (): boolean => useSyncExternalStore(subscribe, getShowDsocialPosts);
