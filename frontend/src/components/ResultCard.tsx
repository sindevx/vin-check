import type { VINResult } from '../types/vehicle';
import { ConfidenceBadge } from './ConfidenceBadge';

interface Props {
  result: VINResult;
  onReset: () => void;
}

const TIER_COLORS = {
  rich: 'bg-emerald-100 text-emerald-800 border-emerald-300',
  standard: 'bg-blue-100 text-blue-800 border-blue-300',
  sparse: 'bg-amber-100 text-amber-800 border-amber-300',
  not_found: 'bg-red-100 text-red-800 border-red-300',
};

const TIER_LABELS = {
  rich: 'Full Profile',
  standard: 'Good Profile',
  sparse: 'Partial Profile',
  not_found: 'Limited Data',
};

function FieldRow({
  label,
  value,
  confidence,
  inferred,
}: {
  label: string;
  value: string | number | null | undefined;
  confidence: number;
  inferred?: boolean;
}) {
  if (!value && value !== 0) return null;
  return (
    <div className="flex items-center justify-between py-2 border-b border-slate-100 last:border-0">
      <span className="text-sm text-slate-500">{label}</span>
      <div className="flex items-center gap-2">
        <span className="text-sm font-medium text-slate-800">{String(value)}</span>
        {inferred && (
          <span className="text-xs text-amber-600 bg-amber-50 px-1.5 py-0.5 rounded">
            inferred
          </span>
        )}
        <ConfidenceBadge value={confidence} />
      </div>
    </div>
  );
}

export function ResultCard({ result, onReset }: Props) {
  const { identity, specs, history_signals, metadata } = result;

  return (
    <div className="w-full max-w-2xl mx-auto mt-6 space-y-4">
      {(result.profile_tier === 'sparse' || result.profile_tier === 'not_found') && (
        <div className="bg-amber-50 border border-amber-200 rounded-xl px-4 py-3 text-sm text-amber-900">
          {history_signals.note ||
            'Some details were inferred from the VIN. Ask the seller for the registration book and a physical inspection before you buy.'}
        </div>
      )}

      {/* Header */}
      <div className="bg-white rounded-2xl border border-slate-200 p-6">
        <div className="flex items-start justify-between mb-4">
          <div>
            <div className="flex items-center gap-2 mb-1">
              <span
                className={`text-xs font-semibold px-2.5 py-1 rounded-full border ${TIER_COLORS[result.profile_tier]}`}
              >
                {TIER_LABELS[result.profile_tier]}
              </span>
              {result.cached && (
                <span className="text-xs text-slate-500 bg-slate-100 px-2 py-0.5 rounded-full">
                  cached
                </span>
              )}
            </div>
            <h2 className="text-xl font-bold text-slate-900">
              {[identity.make?.value, identity.model?.value, identity.model_year?.value]
                .filter(Boolean)
                .join(' ') || result.vin}
            </h2>
            <p className="text-sm text-slate-500 font-mono mt-0.5">{result.vin}</p>
          </div>
          <div className="text-right">
            <p className="text-xs text-slate-400">Overall confidence</p>
            <ConfidenceBadge value={result.overall_confidence} size="md" />
          </div>
        </div>

        {/* Completeness bar */}
        <div>
          <div className="flex justify-between text-xs text-slate-400 mb-1">
            <span>Data completeness</span>
            <span>{Math.round(result.data_completeness_pct)}%</span>
          </div>
          <div className="h-2 bg-slate-100 rounded-full overflow-hidden">
            <div
              className="h-full bg-blue-500 rounded-full transition-all"
              style={{ width: `${result.data_completeness_pct}%` }}
            />
          </div>
        </div>
      </div>

      {/* Identity */}
      <div className="bg-white rounded-2xl border border-slate-200 p-6">
        <h3 className="text-sm font-semibold text-slate-700 uppercase tracking-wide mb-3">
          Identity
        </h3>
        <FieldRow label="Make" value={identity.make?.value} confidence={identity.make?.confidence} inferred={identity.make?.inferred} />
        <FieldRow label="Model" value={identity.model?.value} confidence={identity.model?.confidence} inferred={identity.model?.inferred} />
        <FieldRow label="Year" value={identity.model_year?.value} confidence={identity.model_year?.confidence} />
        <FieldRow label="Trim" value={identity.trim?.value} confidence={identity.trim?.confidence} inferred={identity.trim?.inferred} />
        <FieldRow label="Body Style" value={identity.body_style?.value} confidence={identity.body_style?.confidence} />
        <FieldRow label="Manufacturer" value={identity.manufacturer?.value} confidence={identity.manufacturer?.confidence} />
        <FieldRow label="Country of Manufacture" value={identity.country_of_manufacture?.value} confidence={identity.country_of_manufacture?.confidence} />
        {identity.sources.length > 0 && (
          <p className="text-xs text-slate-400 mt-2">
            Sources: {identity.sources.join(', ')}
          </p>
        )}
      </div>

      {/* Specs */}
      <div className="bg-white rounded-2xl border border-slate-200 p-6">
        <h3 className="text-sm font-semibold text-slate-700 uppercase tracking-wide mb-3">
          Specifications
        </h3>
        <FieldRow label="Engine" value={specs.engine_type?.value} confidence={specs.engine_type?.confidence} inferred={specs.engine_type?.inferred} />
        <FieldRow label="Displacement (CC)" value={specs.engine_displacement_cc?.value} confidence={specs.engine_displacement_cc?.confidence} inferred={specs.engine_displacement_cc?.inferred} />
        <FieldRow label="Fuel Type" value={specs.fuel_type?.value} confidence={specs.fuel_type?.confidence} />
        <FieldRow label="Transmission" value={specs.transmission_type?.value} confidence={specs.transmission_type?.confidence} inferred={specs.transmission_type?.inferred} />
        <FieldRow label="Drivetrain" value={specs.drivetrain?.value} confidence={specs.drivetrain?.confidence} />
        <FieldRow label="Doors" value={specs.doors?.value} confidence={specs.doors?.confidence} />
        <FieldRow label="Seats" value={specs.seats?.value} confidence={specs.seats?.confidence} inferred={specs.seats?.inferred} />
        <FieldRow label="Curb Weight (kg)" value={specs.curb_weight_kg?.value} confidence={specs.curb_weight_kg?.confidence} inferred={specs.curb_weight_kg?.inferred} />
      </div>

      {/* History Signals */}
      <div className="bg-white rounded-2xl border border-slate-200 p-6">
        <h3 className="text-sm font-semibold text-slate-700 uppercase tracking-wide mb-3">
          History Signals
        </h3>
        <div className="flex items-center justify-between py-2">
          <span className="text-sm text-slate-500">Title Status</span>
          <TitleBadge status={history_signals.title_status} />
        </div>

        {history_signals.open_recalls.length > 0 && (
          <div className="mt-3">
            <p className="text-sm font-medium text-red-700 mb-2">
              {history_signals.open_recalls.length} Open Recall(s)
            </p>
            {history_signals.open_recalls.map((r, i) => (
              <div key={i} className="bg-red-50 rounded-lg p-3 mb-2 text-sm">
                <p className="font-medium text-red-800">{r.campaign_id}</p>
                <p className="text-red-600 mt-0.5">{r.component}</p>
                <p className="text-red-700 mt-1 text-xs">{r.summary}</p>
              </div>
            ))}
          </div>
        )}

        {history_signals.note && (
          <p className="text-xs text-slate-400 mt-2 italic">{history_signals.note}</p>
        )}
      </div>

      {/* Meta */}
      <div className="bg-slate-50 rounded-2xl border border-slate-200 p-4">
        <p className="text-xs text-slate-400">
          Searched {metadata.sources_queried.length} sources · {metadata.sources_successful.length} successful ·{' '}
          {metadata.lookup_duration_ms}ms
        </p>
        <p className="text-xs text-slate-400 mt-0.5">
          Stop reason: <span className="font-mono">{metadata.stop_reason}</span>
        </p>
      </div>

      <button
        onClick={onReset}
        className="w-full py-2.5 rounded-xl border-2 border-slate-200 text-slate-600 font-medium hover:border-blue-300 hover:text-blue-600 transition-colors"
      >
        Look up another VIN
      </button>
    </div>
  );
}

function TitleBadge({ status }: { status: string }) {
  const map: Record<string, string> = {
    clean: 'bg-emerald-100 text-emerald-700',
    salvage: 'bg-red-100 text-red-700',
    rebuilt: 'bg-amber-100 text-amber-700',
    unknown: 'bg-slate-100 text-slate-500',
  };
  return (
    <span className={`text-xs font-semibold px-2.5 py-1 rounded-full ${map[status] ?? map.unknown}`}>
      {status.toUpperCase()}
    </span>
  );
}
