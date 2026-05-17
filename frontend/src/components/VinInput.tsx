import { useState } from 'react';

interface Props {
  onSubmit: (vin: string, marketHint?: string) => void;
  loading: boolean;
}

const MARKET_OPTIONS = [
  { value: '', label: 'Auto-detect' },
  { value: 'TH', label: 'Thailand 🇹🇭' },
  { value: 'MY', label: 'Malaysia 🇲🇾' },
  { value: 'SG', label: 'Singapore 🇸🇬' },
  { value: 'VN', label: 'Vietnam 🇻🇳' },
];

export function VinInput({ onSubmit, loading }: Props) {
  const [vin, setVin] = useState('');
  const [market, setMarket] = useState('');
  const [error, setError] = useState('');

  const normalize = (v: string) =>
    v.toUpperCase().replace(/[^A-HJ-NPR-Z0-9]/g, '');

  const handleChange = (e: React.ChangeEvent<HTMLInputElement>) => {
    const val = normalize(e.target.value);
    setVin(val.slice(0, 17));
    setError('');
  };

  const handleSubmit = (e: React.FormEvent) => {
    e.preventDefault();
    if (vin.length !== 17) {
      setError('VIN must be exactly 17 characters');
      return;
    }
    onSubmit(vin, market);
  };

  const confidence = vin.length === 17 ? 100 : Math.round((vin.length / 17) * 100);

  return (
    <form onSubmit={handleSubmit} className="w-full max-w-2xl mx-auto">
      <div className="bg-white rounded-2xl shadow-sm border border-slate-200 p-6 space-y-4">
        <div>
          <label className="block text-sm font-medium text-slate-700 mb-1.5">
            Vehicle Identification Number (VIN)
          </label>
          <div className="relative">
            <input
              type="text"
              value={vin}
              onChange={handleChange}
              placeholder="e.g. 1HGBH41JXMN109186"
              maxLength={17}
              spellCheck={false}
              className={`w-full font-mono text-lg tracking-widest px-4 py-3 rounded-xl border-2 outline-none transition-colors ${
                error
                  ? 'border-red-400 bg-red-50'
                  : vin.length === 17
                    ? 'border-emerald-400 bg-emerald-50'
                    : 'border-slate-200 focus:border-blue-400'
              }`}
            />
            <span className="absolute right-3 top-1/2 -translate-y-1/2 text-sm text-slate-400 font-mono">
              {vin.length}/17
            </span>
          </div>
          {error && <p className="mt-1 text-sm text-red-600">{error}</p>}
          {vin.length > 0 && vin.length < 17 && (
            <div className="mt-2 h-1 bg-slate-100 rounded-full overflow-hidden">
              <div
                className="h-full bg-blue-400 transition-all duration-200 rounded-full"
                style={{ width: `${confidence}%` }}
              />
            </div>
          )}
        </div>

        <div>
          <label className="block text-sm font-medium text-slate-700 mb-1.5">
            Market (optional)
          </label>
          <select
            value={market}
            onChange={(e) => setMarket(e.target.value)}
            className="w-full px-4 py-2.5 rounded-xl border-2 border-slate-200 focus:border-blue-400 outline-none transition-colors bg-white text-slate-700"
          >
            {MARKET_OPTIONS.map((opt) => (
              <option key={opt.value} value={opt.value}>
                {opt.label}
              </option>
            ))}
          </select>
        </div>

        <button
          type="submit"
          disabled={loading || vin.length !== 17}
          className="w-full py-3 px-6 rounded-xl font-semibold text-white transition-all
            bg-blue-600 hover:bg-blue-700 active:scale-[0.98]
            disabled:bg-slate-300 disabled:cursor-not-allowed"
        >
          {loading ? 'Searching...' : 'Look Up Vehicle'}
        </button>
      </div>
    </form>
  );
}
