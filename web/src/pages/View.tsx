import { useEffect, useRef, useState } from "react";
import { getRouteApi } from "@tanstack/react-router";

import { APIClient, APIError } from "@api/client";
import { useDesign } from "@designs/store";
import type { ViewState } from "@designs/types";
import { decodeEnvelope, deriveAccessToken, open, parseKey, validID } from "@lib/secret";
import { focusHeading } from "@utils/utils";

const route = getRouteApi("/s/$id");

interface LinkParts {
  id: string;
  key: Uint8Array;
}

// readLink takes the key from the fragment of the address the page was opened with.
const readLink = (id: string): LinkParts | null => {
  if (!validID(id)) {
    return null;
  }

  try {
    return { id, key: parseKey(decodeURIComponent(window.location.hash.slice(1))) };
  } catch {
    return null;
  }
};

// forgetKey drops the key from the address bar and the tab's history entry once the secret is
// read, since it opens nothing any more.
const forgetKey = () => {
  if (window.location.hash !== "") {
    window.history.replaceState(window.history.state, "", window.location.pathname + window.location.search);
  }
};

export function ViewSecret() {
  const { id } = route.useParams();
  const design = useDesign();
  const [link] = useState(() => readLink(id));
  const [state, setState] = useState<ViewState>(link ? { kind: "checking" } : { kind: "invalid" });
  const [attempt, setAttempt] = useState(0);
  const firstState = useRef(true);

  // Loading the page only asks whether the secret is there. Chat apps and mail scanners open links
  // on their own, and must not burn the secret.
  useEffect(() => {
    if (!link) {
      return;
    }

    let cancelled = false;

    (async () => {
      try {
        const token = await deriveAccessToken(link.key);
        const expiresAt = await APIClient.secrets.peek(link.id, token);
        if (!cancelled) {
          setState({ kind: "waiting", expiresAt });
        }
      } catch (err) {
        if (!cancelled) {
          setState(err instanceof APIError && err.kind === "gone" ? { kind: "gone" } : { kind: "unreachable", during: "check" });
        }
      }
    })();

    return () => {
      cancelled = true;
    };
  }, [link, attempt]);

  // Each new state takes the focus to its heading, so a screen reader announces what happened.
  useEffect(() => {
    if (firstState.current) {
      firstState.current = false;

      return;
    }

    if (state.kind !== "revealing") {
      focusHeading();
    }
  }, [state.kind]);

  const reveal = async () => {
    if (!link || state.kind !== "waiting") {
      return;
    }

    setState({ kind: "revealing", expiresAt: state.expiresAt });

    let blob: Uint8Array;
    try {
      const token = await deriveAccessToken(link.key);
      blob = (await APIClient.secrets.take(link.id, token)).blob;
    } catch (err) {
      setState(err instanceof APIError && err.kind === "gone" ? { kind: "gone" } : { kind: "unreachable", during: "reveal" });

      return;
    }

    // From here the secret is deleted on the server, whatever happens next.
    try {
      const envelope = decodeEnvelope(await open(link.key, blob));
      forgetKey();
      setState({ kind: "revealed", envelope });
    } catch {
      setState({ kind: "unreadable" });
    }
  };

  const retry = () => {
    setState({ kind: "checking" });
    setAttempt((n) => n + 1);
  };

  return <design.View id={id} state={state} onReveal={reveal} onRetry={retry}/>;
}
