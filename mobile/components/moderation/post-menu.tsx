import { useState } from "react";
import { Pressable, StyleSheet } from "react-native";
import { useRouter } from "expo-router";
import Ionicons from "@expo/vector-icons/Ionicons";
import { Post } from "@gno/types";
import { selectAccount, selectIsGuest, selectModerationSupported, selectViewer, useAppSelector } from "@gno/redux";
import { contentKey } from "@gno/moderation/filter";
import { theme } from "@gno/styles/theme";
import { ActionSheet } from "./action-sheet";

/**
 * The "…" button of a post, and its menu. Nothing on one's own post, on a stub, or (for a signed-in user)
 * on a realm without moderation. A guest reports by email.
 */
export function PostMenuButton({ post }: { post: Post }) {
  const router = useRouter();
  const [open, setOpen] = useState(false);
  const account = useAppSelector(selectAccount);
  const guest = useAppSelector(selectIsGuest);
  const supported = useAppSelector(selectModerationSupported);
  const reported = useAppSelector(selectViewer).reported.includes(contentKey(post));

  if (post.hidden || post.creator === account?.bech32 || (!guest && !supported)) return null;

  const report = () =>
    router.navigate({
      pathname: "/report",
      params: {
        kind: "post",
        userPostsAddr: post.user_posts_addr,
        threadId: String(post.thread_id),
        postId: String(post.id),
        name: post.user.name,
      },
    });

  const item = guest
    ? { label: "Report by email", icon: "mail-outline" as const, onPress: report }
    : reported
      ? { label: "Reported", icon: "flag" as const, disabled: true, onPress: () => {} }
      : { label: "Report post", icon: "flag-outline" as const, destructive: true, onPress: report };

  return (
    <>
      <Pressable
        onPress={() => setOpen(true)}
        accessibilityRole="button"
        accessibilityLabel="More"
        style={styles.button}
        hitSlop={4}
      >
        <Ionicons name="ellipsis-horizontal" size={18} color={theme.colors.textMuted} />
      </Pressable>
      <ActionSheet visible={open} items={[item]} onClose={() => setOpen(false)} />
    </>
  );
}

const styles = StyleSheet.create({
  // A 44 pt hit area which doesn't make the row taller.
  button: { width: 44, height: 44, marginVertical: -14, marginRight: -12, alignItems: "center", justifyContent: "center", marginLeft: "auto" },
});
