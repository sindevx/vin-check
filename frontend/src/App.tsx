import { LoadingState } from './components/LoadingState';
import { ResultCard } from './components/ResultCard';
import { VinInput } from './components/VinInput';
import { useVinLookup } from './hooks/useVinLookup';

export default function App() {
  const { state, lookup, reset } = useVinLookup();
  const isLoading = state.status === 'submitting' || state.status === 'polling';

  return (
    <div className="min-h-screen bg-gradient-to-b from-slate-50 to-white">
      <div className="max-w-2xl mx-auto px-4 py-12">
        {/* Header */}
        <div className="text-center mb-10">
          <div className="inline-flex items-center gap-2 bg-blue-50 border border-blue-200 rounded-full px-4 py-1.5 mb-4">
            <span className="w-2 h-2 bg-blue-500 rounded-full animate-pulse" />
            <span className="text-sm text-blue-700 font-medium">VIN Intelligence — SEA Markets</span>
          </div>
          <h1 className="text-4xl font-bold text-slate-900 mb-3">
            Know Your Vehicle
          </h1>
          <p className="text-slate-500 text-lg max-w-md mx-auto">
            Enter any VIN to instantly decode specs, history signals, and open recalls
            from official sources.
          </p>
        </div>

        {/* VIN Input — always visible unless showing result */}
        {state.status !== 'complete' && (
          <VinInput onSubmit={lookup} loading={isLoading} />
        )}

        {/* Loading */}
        {state.status === 'polling' && (
          <LoadingState jobId={state.jobId} attempt={state.attempt} />
        )}
        {state.status === 'submitting' && <LoadingState attempt={0} />}

        {/* Error */}
        {state.status === 'error' && (
          <div className="mt-6 w-full max-w-2xl mx-auto bg-red-50 border border-red-200 rounded-2xl p-6 text-center">
            <p className="text-red-700 font-medium mb-3">{state.message}</p>
            <button
              onClick={reset}
              className="text-sm text-red-600 underline underline-offset-2"
            >
              Try again
            </button>
          </div>
        )}

        {/* Result */}
        {state.status === 'complete' && (
          <ResultCard result={state.result} onReset={reset} />
        )}

        {/* Footer */}
        <p className="text-center text-xs text-slate-400 mt-10">
          Data sourced from NHTSA VPIC, manufacturer decoders, and CarQuery. For informational purposes only.
        </p>
      </div>
    </div>
  );
}
