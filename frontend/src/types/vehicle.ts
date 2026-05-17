export interface ConfidenceField {
  value: string | number | null;
  confidence: number;
  sources: string[];
  inferred?: boolean;
}

export interface IdentityGroup {
  make: ConfidenceField;
  model: ConfidenceField;
  model_year: ConfidenceField;
  trim: ConfidenceField;
  body_style: ConfidenceField;
  country_of_manufacture: ConfidenceField;
  manufacturer: ConfidenceField;
  plant_city: ConfidenceField;
  confidence: number;
  sources: string[];
}

export interface SpecsGroup {
  engine_displacement_cc: ConfidenceField;
  engine_type: ConfidenceField;
  fuel_type: ConfidenceField;
  transmission_type: ConfidenceField;
  drivetrain: ConfidenceField;
  doors: ConfidenceField;
  seats: ConfidenceField;
  curb_weight_kg: ConfidenceField;
  confidence: number;
  sources: string[];
}

export interface RecallItem {
  campaign_id: string;
  component: string;
  summary: string;
  status: string;
  remedy_url?: string;
}

export interface HistorySignalsGroup {
  title_status: 'clean' | 'salvage' | 'rebuilt' | 'unknown';
  open_recalls: RecallItem[];
  note?: string;
  sources: string[];
}

export interface MarketHintsGroup {
  price_range_min?: number;
  price_range_max?: number;
  currency?: string;
  note?: string;
  sources: string[];
}

export interface ResultMeta {
  stop_reason: string;
  sources_queried: string[];
  sources_successful: string[];
  lookup_duration_ms: number;
  queried_at: string;
}

export interface VINResult {
  result_id: string;
  vin: string;
  profile_tier: 'rich' | 'standard' | 'sparse' | 'not_found';
  overall_confidence: number;
  data_completeness_pct: number;
  cached: boolean;
  identity: IdentityGroup;
  specs: SpecsGroup;
  history_signals: HistorySignalsGroup;
  market_hints: MarketHintsGroup;
  seller_prompt?: { requested_fields: string[]; message: string };
  metadata: ResultMeta;
}

export interface JobState {
  job_id: string;
  status: 'pending' | 'processing' | 'complete' | 'error';
  vin: string;
  result?: VINResult;
  error?: string;
  created_at: string;
  updated_at: string;
}

export interface LookupPendingResponse {
  status: 'pending';
  job_id: string;
  estimated_seconds: number;
  poll_url: string;
}

export interface LookupCachedResponse {
  status: 'complete';
  cached: boolean;
  data: VINResult;
}
