interface Props {
  jobId?: string;
  attempt?: number;
}

const STEPS = [
  'Contacting official databases...',
  'Querying manufacturer records...',
  'Checking recall databases...',
  'Fetching spec data...',
  'Synthesizing results...',
];

export function LoadingState({ attempt = 0 }: Props) {
  const stepIndex = Math.min(Math.floor(attempt / 3), STEPS.length - 1);

  return (
    <div className="w-full max-w-2xl mx-auto mt-6">
      <div className="bg-white rounded-2xl border border-slate-200 p-8 text-center space-y-6">
        <div className="flex items-center justify-center">
          <div className="w-12 h-12 rounded-full border-4 border-blue-100 border-t-blue-600 animate-spin" />
        </div>
        <div>
          <p className="text-slate-700 font-medium">{STEPS[stepIndex]}</p>
          <p className="text-sm text-slate-400 mt-1">
            Searching {Math.min(attempt * 2, 7)} sources across 4 markets
          </p>
        </div>
        <div className="flex justify-center gap-1.5">
          {STEPS.map((_, i) => (
            <div
              key={i}
              className={`h-1.5 rounded-full transition-all duration-500 ${
                i <= stepIndex ? 'w-8 bg-blue-500' : 'w-4 bg-slate-200'
              }`}
            />
          ))}
        </div>
      </div>
    </div>
  );
}
