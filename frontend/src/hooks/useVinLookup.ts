import { useCallback, useRef, useState } from 'react';
import { isComplete, pollJob, submitLookup } from '../api/vinApi';
import type { VINResult } from '../types/vehicle';

type State =
  | { status: 'idle' }
  | { status: 'submitting' }
  | { status: 'polling'; jobId: string; attempt: number }
  | { status: 'complete'; result: VINResult; cached: boolean }
  | { status: 'error'; message: string };

const POLL_INTERVAL_MS = 2000;
const MAX_POLL_ATTEMPTS = 20; // 40 seconds max

export function useVinLookup() {
  const [state, setState] = useState<State>({ status: 'idle' });
  const timerRef = useRef<ReturnType<typeof setTimeout>>();

  const clearTimer = () => {
    if (timerRef.current) clearTimeout(timerRef.current);
  };

  const startPolling = useCallback((jobId: string, attempt = 0) => {
    if (attempt >= MAX_POLL_ATTEMPTS) {
      setState({ status: 'error', message: 'Lookup timed out. Please try again.' });
      return;
    }

    setState((prev) =>
      prev.status === 'polling' || attempt === 0
        ? { status: 'polling', jobId, attempt }
        : prev,
    );

    timerRef.current = setTimeout(async () => {
      try {
        const job = await pollJob(jobId);

        if (job.status === 'error') {
          setState({ status: 'error', message: job.error ?? 'Lookup failed' });
          return;
        }

        if (isComplete(job)) {
          setState({ status: 'complete', result: job.result, cached: false });
          return;
        }

        // Still pending/processing — poll again
        startPolling(jobId, attempt + 1);
      } catch (e) {
        setState({ status: 'error', message: String(e) });
      }
    }, POLL_INTERVAL_MS);
  }, []);

  const lookup = useCallback(
    async (vin: string, marketHint?: string) => {
      clearTimer();
      setState({ status: 'submitting' });

      try {
        const response = await submitLookup({ vin, marketHint });

        if (response.status === 'complete') {
          setState({ status: 'complete', result: response.data, cached: true });
          return;
        }

        startPolling(response.job_id);
      } catch (e) {
        setState({ status: 'error', message: String(e) });
      }
    },
    [startPolling],
  );

  const reset = useCallback(() => {
    clearTimer();
    setState({ status: 'idle' });
  }, []);

  return { state, lookup, reset };
}
