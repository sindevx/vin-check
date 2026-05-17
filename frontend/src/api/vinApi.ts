import type {
  JobState,
  LookupCachedResponse,
  LookupPendingResponse,
  VINResult,
} from '../types/vehicle';

const BASE = '/api/v1';

export interface LookupOptions {
  vin: string;
  marketHint?: string;
  requesterRole?: string;
  includeRecalls?: boolean;
}

export async function submitLookup(
  opts: LookupOptions,
): Promise<LookupCachedResponse | LookupPendingResponse> {
  const res = await fetch(`${BASE}/vin/lookup`, {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({
      vin: opts.vin,
      market_hint: opts.marketHint ?? '',
      requester_role: opts.requesterRole ?? 'buyer',
      options: {
        depth: 'standard',
        include_market_pricing: true,
        include_history_signals: true,
        include_recalls: opts.includeRecalls ?? true,
      },
    }),
  });

  if (!res.ok && res.status !== 202) {
    const err = await res.json().catch(() => ({}));
    throw new Error(err?.message ?? `Lookup failed: ${res.status}`);
  }

  return res.json();
}

export async function pollJob(jobId: string): Promise<JobState> {
  const res = await fetch(`${BASE}/vin/jobs/${jobId}`);
  if (!res.ok) {
    const err = await res.json().catch(() => ({}));
    throw new Error(err?.message ?? `Poll failed: ${res.status}`);
  }
  return res.json();
}

export function isComplete(j: JobState): j is JobState & { result: VINResult } {
  return j.status === 'complete' && j.result != null;
}
