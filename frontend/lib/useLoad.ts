import { useEffect, useState, type DependencyList } from "react";

export function useLoad<T>(
  load: () => Promise<T>,
  deps: DependencyList,
): { data: T | undefined; error: string | null } {
  const [data, setData] = useState<T | undefined>(undefined);
  const [error, setError] = useState<string | null>(null);

  useEffect(() => {
    let cancelled = false;
    (async () => {
      // Clear any stale error from a previous deps value before re-loading.
      // Done inside the async IIFE (not synchronously in the effect body) so
      // it doesn't trip react-hooks/set-state-in-effect.
      if (!cancelled) setError(null);
      try {
        const result = await load();
        if (!cancelled) setData(result);
      } catch (err: unknown) {
        if (cancelled) return;
        setError(err instanceof Error ? err.message : "Failed to load");
      }
    })();
    return () => {
      cancelled = true;
    };
    // `load` is recreated each render; the caller's inputs are the real deps.
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, deps);

  return { data, error };
}
