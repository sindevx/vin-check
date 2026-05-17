# PRD-VIN-Vehicle-Intelligence.md
**Product:** VIN Vehicle Intelligence Platform — Second-Hand Car Marketplace  
**Version:** 1.0 — Draft for Review  
**Date:** 2026-05-17  
**Author:** Product & Architecture (Claude Code session)  
**Status:** Ready for squad estimation

---

## 1. Executive Summary

The VIN Vehicle Intelligence Platform is a web-based product that enables private sellers, dealers, and buyers of used cars across Southeast Asia (Thailand, Malaysia, Singapore, Vietnam — **SEA-4**) to retrieve a comprehensive, AI-synthesized vehicle profile by entering a Vehicle Identification Number (VIN). The backend orchestrates queries across multiple licensed and public data sources — government registries, OEM decoders, recall databases, title/history providers, and market-listing aggregators — normalizing results into a single canonical profile returned to the UI. When data is incomplete, the system continues discovery using progressively broader query strategies until useful information is found or all configured sources are exhausted.

The platform presents role-specific views: sellers receive listing-prep guidance and pricing hints; buyers receive due-diligence signals including history flags, open recalls, and title status. AI is used exclusively for orchestration, normalization, and synthesis with source citations — never to invent specifications or fabricate history.

**Assumption A1 — No licensed data contracts exist today.** The PRD defines a recommended sourcing strategy; procurement is a pre-MVP dependency.

---

### Thai Summary — สรุปผลิตภัณฑ์

แพลตฟอร์ม VIN Vehicle Intelligence ช่วยให้ผู้ขายและผู้ซื้อรถมือสองในอาเซียน (ไทย มาเลเซีย สิงคโปร์ เวียดนาม) ค้นหาข้อมูลรถยนต์ครบถ้วนด้วยการกรอกหมายเลข VIN เพียงครั้งเดียว ระบบจะค้นหาข้อมูลจากหลายแหล่งโดยอัตโนมัติ ได้แก่ ทะเบียนรัฐบาล ผู้ผลิตรถยนต์ ฐานข้อมูลประวัติ และตลาดซื้อขาย จากนั้นรวบรวมเป็นโปรไฟล์มาตรฐานพร้อมคะแนนความเชื่อมั่น ระบบ AI ทำหน้าที่ประสานงานและสรุปข้อมูลจากแหล่งที่มา โดยไม่สร้างข้อมูลขึ้นเอง รองรับรถทุกรุ่น ทุกยี่ห้อ และทุกปีผลิต พร้อมจัดการกรณีที่ข้อมูลไม่ครบถ้วนอย่างโปร่งใส

---

## 2. Goals & Non-Goals

### Goals

| # | Goal | Success Indicator |
|---|------|-------------------|
| G-1 | Any user can enter a VIN and receive a normalized vehicle profile within 30 seconds | Lookup success rate ≥ 70% at MVP |
| G-2 | The system exhausts all configured sources before declaring "not found" | Zero premature not-found responses validated by audit log |
| G-3 | All data is cited to a source; AI never invents facts | Source attribution present on 100% of returned fields |
| G-4 | Sellers receive actionable listing guidance from results | Seller task completion rate ≥ 65% |
| G-5 | Buyers receive trust signals (title, recalls, history flags) | Buyer satisfaction score ≥ 4.0/5.0 in pilot |
| G-6 | Platform is extensible to new markets, makes, and sources without code rewrites | New source onboarded in < 5 engineering days |
| G-7 | Data handling complies with PDPA (TH), PDPA (MY), PDPA (SG 2012), and Vietnam Cybersecurity Law | Zero compliance findings in legal audit pre-launch |

### Non-Goals (MVP)

- Payment processing, escrow, or transaction management
- In-platform buyer/seller chat or messaging
- Vehicle financing or insurance quote generation
- Real-time GPS or telematics data
- Dealer inventory management (beyond lookup)
- Mobile native app (web-responsive only at MVP)
- Plate-to-VIN lookup (deferred to Phase 2 pending legal review per market)
- Guaranteed 100% field completeness for every VIN (graceful degradation is the contract)
- Fabrication or estimation of missing specs (confidence-flagged inference only)
- Bulk import / CSV upload (Phase 2)

---

## 3. Personas & Jobs-to-be-Done

### Persona 1 — Private Seller (Narin, Thailand)

**Background:** Individual selling their own vehicle; price-conscious, not a car expert.  
**Device:** Mobile browser, occasionally desktop.  
**Jobs-to-be-Done:**

| Job | Desired Outcome |
|-----|-----------------|
| Establish a fair asking price | Comparable market listings in THB within the last 90 days |
| Build buyer trust in the listing | Vehicle history signals and recall status to display in listing |
| Fill out listing details quickly | Auto-populated spec fields from VIN (make, model, year, trim, engine) |
| Know what is unknown so they can disclose it | Clear "unknown" fields with prompts to provide seller-supplied data |

**Pain points today:** Manually searching multiple websites, inconsistent data, no single Thai-language source of truth.

---

### Persona 2 — Licensed Dealer (Khun Wiroj, Bangkok)

**Background:** Small to mid-size used-car dealer processing 20–100 vehicles/month.  
**Device:** Desktop browser, occasionally tablet.  
**Jobs-to-be-Done:**

| Job | Desired Outcome |
|-----|-----------------|
| Quickly assess incoming trade-in | History flags and title status in < 15 seconds |
| Price stock accurately | Market pricing data per region |
| Prepare compliant listings at scale | Bulk VIN lookup (Phase 2) |
| Flag high-risk vehicles before purchase | Salvage, flood, odometer rollback signals |

---

### Persona 3 — Private Buyer (Wei, Singapore / Kuala Lumpur)

**Background:** Individual researching a specific used vehicle before purchase; tech-savvy.  
**Device:** Desktop browser primary, mobile secondary.  
**Jobs-to-be-Done:**

| Job | Desired Outcome |
|-----|-----------------|
| Verify seller's claims match VIN data | Spec match confirmation (year, trim, engine) |
| Understand vehicle history risks | Title status, accident count, theft record |
| Check for open safety recalls | Open recall list with remedy availability |
| Assess whether price is fair | Market price range for make/model/year/trim |
| Detect grey-market or imported vehicles | Country of manufacture, export/import flag |

---

## 4. User Journeys

### Happy Path — Rich Result

```
1. User visits VIN lookup page
2. User enters 17-char VIN; optionally selects market (TH / MY / SG / VN)
3. Client validates format (instant) → displays "Checking VIN…"
4. API returns job_id (< 500 ms); UI shows loading skeleton with progress indicator
5. Backend queries sources in priority order (≤ 30 s total)
6. UI polls job status; first partial result displayed within 5 s (identity + specs)
7. History signals and market hints stream in as sources respond
8. Full canonical profile displayed with confidence scores and source badges
9. Role-specific CTA shown: "Use this data in your listing" (seller) or "Download report" (buyer)
```

---

### Failure Path 1 — Invalid VIN Format

```
1. User enters VIN with wrong length, illegal characters (I/O/Q), or failed check digit
2. Client-side validation fires immediately (no API call)
3. Specific inline error displayed (see §6 for error copy)
4. User corrects VIN or is offered "Proceed anyway" for pre-1981 / non-standard vehicles
5. If "Proceed anyway": system runs discovery with reduced confidence, notes non-standard format
```

---

### Failure Path 2 — Valid VIN, No Data Found After All Retries

```
1. VIN passes validation; job is created
2. All configured sources queried; all return no data for this VIN
3. Job status: "not_found" after 30 s or source exhaustion
4. UI displays: "We could not find data for this VIN. This may be an uncommon import,
   a very recent registration, or a pre-database vehicle."
5. Seller path: Manual data entry form pre-populated with VIN-decoded identity fields
   (make/model/year from WMI) — user adds trim, specs, color, odometer
6. Buyer path: Advisory message to request physical documents from seller;
   link to relevant government registry check per market
7. Audit log records VIN as "not_found" for team triage and source improvement
```

---

### Failure Path 3 — Partial Data (Sparse Profile)

```
1. VIN returns data from some sources but key fields are missing
2. Profile tier set to "sparse"; data_completeness_pct < 40%
3. UI displays found data with "Limited data" banner
4. Per-section confidence badges show which fields are verified vs inferred
5. Seller: prompted to fill missing fields via seller-supplement form
6. Buyer: advised that history signals are incomplete; recommended actions shown
   (e.g., "Request service history documents from seller")
7. System notes which sources failed; engineering team alerted via observability
   dashboard if failure rate for a source exceeds threshold
```

---

### Failure Path 4 — Source Timeout / Degraded Discovery

```
1. One or more sources time out during lookup (> per-source timeout threshold)
2. Discovery engine marks timed-out sources as "skipped" and continues with remaining sources
3. Result returned with sources_skipped field populated
4. If critical sources (tier-1 government registry) timed out: confidence score penalised
5. UI notes: "Some data sources were unavailable. Results may be incomplete."
6. Retry available: user can trigger re-lookup (rate-limited per §11)
```

---

## 5. Functional Requirements

> **Priority key:** M = Must Have (MVP), S = Should Have (MVP), C = Could Have (Phase 2), W = Won't Have (this release)

| ID | Requirement | Priority | Rationale | Acceptance Criteria |
|----|-------------|----------|-----------|---------------------|
| FR-001 | System MUST accept a 17-character alphanumeric VIN as primary lookup key | M | Core product entry point | AC: POST /api/v1/vin/lookup accepts any 17-char string and routes to validation |
| FR-002 | System MUST validate VIN format per ISO 3779 rules (character set, length, position constraints) | M | Prevent downstream source errors | AC: Invalid chars (I, O, Q), wrong length return 400 with field-level error; valid VINs proceed |
| FR-003 | System MUST validate the check digit (position 9) for US-standard VINs | M | Catches common VIN transcription errors and tampering | AC: Check digit mismatch returns validation error with user-friendly explanation; EU/Asian VINs where check digit is not enforced return a "check digit advisory" warning, not a hard block |
| FR-004 | System MUST normalize VIN to uppercase and strip whitespace before processing | M | Prevent duplicate cache entries | AC: "tmlbb3be50a123456" normalizes to "TMLBB3BE50A123456"; leading/trailing spaces removed |
| FR-005 | System SHOULD accept an optional market hint (TH, MY, SG, VN, or ISO 3166-1 alpha-2) | S | Improves source-selection and data interpretation | AC: Market hint passed to discovery engine; defaults to "AUTO" (inferred from WMI) |
| FR-006 | System MUST return a job_id immediately for any lookup not satisfied from cache | M | Supports async pattern for long-running lookups | AC: Non-cached lookup returns 202 + job_id within 500 ms |
| FR-007 | System MUST cache results and serve cached responses for repeat VIN lookups within TTL | M | Cost and latency control | AC: Second lookup for same VIN returns 200 + cached result within 500 ms; TTL configurable (default 24 h) |
| FR-008 | Discovery engine MUST query at minimum 3 independent source types per lookup | M | Source diversity reduces single-point-of-failure | AC: Audit log shows ≥ 3 source types attempted per lookup |
| FR-009 | Discovery engine MUST rotate to alternative sources when primary source fails or returns no data | M | "Search until found" behaviour | AC: If source A returns no data, engine proceeds to source B automatically without user action |
| FR-010 | System MUST apply retry policy with exponential backoff per source (max 3 retries per source, 500 ms / 1 s / 2 s) | M | Handle transient source failures | AC: Source failure triggers retry; third failure marks source as skipped; next source attempted |
| FR-011 | Discovery engine MUST stop when: (a) rich profile threshold met, (b) all sources exhausted, or (c) global timeout (30 s) reached | M | Prevent infinite loops | AC: No lookup exceeds 30 s wall-clock time; stop reason recorded in audit log |
| FR-012 | AI synthesizer MUST assign a confidence score (0.00–1.00) to each returned field | M | Anti-hallucination and buyer trust | AC: Every field in response includes a `confidence` value; fields inferred without direct source score ≤ 0.50 |
| FR-013 | AI synthesizer MUST attribute every non-inferred field to at least one source | M | Prevent fabrication | AC: `sources` array non-empty for all fields with confidence > 0.50; zero fabricated specs in QA test set |
| FR-014 | System MUST return "unknown" (not a guess) for fields where no source provided data | M | User trust and legal safety | AC: Missing fields return `null` with a `data_available: false` flag; never a made-up value |
| FR-015 | System MUST look up open safety recalls from at least one official recall database | M | Safety obligation; regulatory expectation | AC: Recall section populated for VINs with known NHTSA or regional recall records; open recalls flagged prominently |
| FR-016 | System MUST aggregate history signals (title status, reported accidents, theft record) when licensed source provides them | M | Core buyer due-diligence feature | AC: History section present in response; title_status field has one of: clean / salvage / rebuilt / flood / lemon / unknown |
| FR-017 | System SHOULD return market pricing hints (min/max listing price per market, date range, source) | S | Seller pricing and buyer reference | AC: market_hints section populated with at least one market's price range for ≥ 60% of SEA-4 lookups |
| FR-018 | UI MUST display a seller-specific view with listing-prep CTA and manual supplement form | M | Core seller job-to-be-done | AC: When role=seller, UI renders supplement form for missing fields; data pre-populated from VIN decode |
| FR-019 | UI MUST display a buyer-specific view with trust signals prominently presented | M | Core buyer job-to-be-done | AC: Title status, recall count, and accident count rendered in a dedicated "Buyer Summary" card |
| FR-020 | System MUST handle "not found after all retries" gracefully with user-facing message and manual fallback | M | Product completeness — every VIN has an outcome | AC: not_found response includes human-readable explanation and recommended next steps per role |
| FR-021 | System MUST display progressive partial results as sources respond, not wait for full completion | M | Perceived performance; reduces abandonment | AC: First partial result rendered within 5 s of job creation for ≥ 90% of lookups |
| FR-022 | System SHOULD log a full audit trail per lookup (VIN, sources attempted, sources succeeded, stop reason, confidence) | S | Debugging, source quality monitoring, legal defence | AC: Audit record created for 100% of lookups; accessible via internal admin API |
| FR-023 | System SHOULD detect and flag VIN check-digit tampering or WMI mismatch vs declared make | S | Trust & Safety | AC: Tamper signal set to true when check digit invalid or WMI does not match any known manufacturer for declared make |
| FR-024 | System MUST display salvage, flood, and rebuilt title flags when available from licensed source | M | Buyer safety | AC: Title flags render as coloured warning badges; tooltip explains flag definition |
| FR-025 | System MUST support pre-1981 vehicles and non-standard VIN formats with reduced-confidence processing | M | Graceful degradation for edge cases | AC: VIN < 17 chars routes to "non-standard" discovery path; result includes non_standard_vin: true flag |
| FR-026 | Dealer bulk VIN lookup (CSV upload, batch job) | C | Phase 2 | — |
| FR-027 | Plate-to-VIN lookup (opt-in, market-specific legal compliance) | C | Phase 2 pending legal review | — |
| FR-028 | Saved VINs / watchlist with change alerts | C | Phase 2 | — |
| FR-029 | PDF report export | C | Phase 2 | — |
| FR-030 | B2B API key monetisation | W | Phase 3 | — |

---

## 6. VIN Input & Validation

### 6.1 Standard Format (ISO 3779 / FMVSS 115, post-1981)

| Position | Name | Length | Valid Characters | Notes |
|----------|------|--------|-----------------|-------|
| 1–3 | WMI (World Manufacturer Identifier) | 3 | A–Z, 0–9 (no I, O, Q) | Position 3 = 9 for manufacturers producing < 500/yr |
| 4–9 | VDS (Vehicle Descriptor Section) | 6 | A–Z, 0–9 (no I, O, Q) | Manufacturer-defined; includes check digit at position 9 |
| 9 | Check digit | 1 | 0–9, X | Mandatory for US; advisory for EU/Asian; see §6.3 |
| 10 | Model year | 1 | A–H, J–N, P, R–T, V–Y, 1–9 | Cyclic from 1980; see §6.4 |
| 11 | Plant code | 1 | A–Z, 0–9 (no I, O, Q) | Manufacturer-defined |
| 12–17 | VIS (Vehicle Identifier Section) | 6 | A–Z, 0–9 (no I, O, Q) | Sequential production number |

**Total: 17 characters. Characters I (India), O (Oscar), Q (Quebec) MUST be rejected.**

### 6.2 Regional Variations

| Market | Notes | Handling |
|--------|-------|----------|
| Thailand (TH) | Standard 17-char; locally assembled vehicles use WMIs issued to TH manufacturers (e.g., TML=Toyota Motor Thailand, MHF=Toyota Motor Thailand alt, AA1=Nissan Thailand) | Standard validation |
| Malaysia (MY) | Standard 17-char; PM1=Proton, WMI=Perodua (various) | Standard validation |
| Singapore (SG) | Vehicles typically imported; VIN from country of origin (JP, DE, US, etc.) | Validate per origin WMI |
| Vietnam (VN) | Standard for vehicles assembled post-2000; older/imported may differ | Standard + non-standard fallback |
| Grey-market imports | VIN from origin market; may not match Thai/SEA registration expectations | Flag as export_import: true; validate per WMI origin |
| Pre-1981 US vehicles | Variable length, no standard format | Route to non-standard path; WMI-only decode attempted |
| Commercial / heavy vehicle | Some use 17-char non-passenger WMIs (e.g., trailers, motorcycles share VIN standard) | Detected via WMI; body_style adjusted |

### 6.3 Check Digit Algorithm (Position 9)

1. Assign transliteration values: A=1, B=2, C=3, D=4, E=5, F=6, G=7, H=8, J=1, K=2, L=3, M=4, N=5, P=7, R=9, S=2, T=3, U=4, V=5, W=6, X=7, Y=8, Z=9; digits = face value.
2. Position weights: `8 7 6 5 4 3 2 10 0 9 8 7 6 5 4 3 2`
3. Sum = Σ(transliteration[char] × weight[position])
4. Check digit = Sum mod 11; if result = 10, check digit = "X".
5. **Hard block** if: (a) position 9 char is not 0–9 or X, or (b) computed ≠ provided AND WMI origin is US/Canada/Mexico.
6. **Advisory warning only** (not a block) for EU, JP, KR, TH, and other non-US WMI origins where check digit rule is not mandated.

### 6.4 Model Year Encoding (Position 10)

| Char | Year | Char | Year | Char | Year |
|------|------|------|------|------|------|
| A | 1980/2010 | N | 1992/2022 | 8 | 2008 |
| B | 1981/2011 | P | 1993/2023 | 9 | 2009 |
| C | 1982/2012 | R | 1994/2024 | — | — |
| D | 1983/2013 | S | 1995/2025 | — | — |
| E | 1984/2014 | T | 1996/2026 | — | — |
| F | 1985/2015 | V | 1997 | — | — |
| G | 1986/2016 | W | 1998 | — | — |
| H | 1987/2017 | X | 1999 | — | — |
| J | 1988/2018 | Y | 2000 | — | — |
| K | 1989/2019 | 1 | 2001 | — | — |
| L | 1990/2020 | 2 | 2002 | — | — |
| M | 1991/2021 | … | … | — | — |

**Ambiguity:** Characters A–H and J–N are reused every 30 years. Discovery engine resolves ambiguity using WMI production start date and production sequence numbers where available.

### 6.5 Normalization Steps (applied before any API call)

1. Strip all whitespace and hyphens
2. Convert to uppercase
3. Reject or substitute common OCR misreads (0↔O, 1↔I, 5↔S) — flag as "OCR-corrected" in response; do **not** silently substitute for check-digit validation
4. Validate length (warn if < 17, block if > 17)
5. Validate character set (reject I, O, Q)
6. Validate check digit per §6.3
7. Extract WMI, VDS, VIS fields

### 6.6 UX Validation Errors

| Condition | User-Facing Message (EN) | User-Facing Message (TH) |
|-----------|--------------------------|--------------------------|
| Length < 17 | "VIN must be exactly 17 characters. You entered N." | "VIN ต้องมี 17 ตัวอักษร คุณกรอก N ตัว" |
| Length > 17 | "VIN must be exactly 17 characters. Please check for extra characters." | "VIN ต้องมี 17 ตัวอักษร กรุณาตรวจสอบตัวอักษรส่วนเกิน" |
| Illegal character | "VIN contains an invalid character: [X]. The letters I, O, and Q are never used in a VIN." | "VIN มีตัวอักษรที่ไม่ถูกต้อง: [X] ตัว I, O, Q ไม่ใช้ใน VIN" |
| Check digit mismatch (US VIN) | "The VIN check digit does not match. Please re-enter carefully or photograph your VIN plate." | "เลขตรวจสอบ VIN ไม่ถูกต้อง กรุณากรอกใหม่หรือถ่ายรูป VIN ของคุณ" |
| Unknown WMI | "VIN prefix not recognized. This may be a rare or imported vehicle — we'll search anyway." | "ไม่รู้จักรหัสผู้ผลิต อาจเป็นรถนำเข้าหรือรุ่นหายาก — เราจะค้นหาต่อไป" |
| Non-standard (< 17 chars accepted) | "This appears to be a pre-1981 or non-standard VIN. Results may be limited." | "VIN นี้อาจเป็นรูปแบบก่อนปี 1981 ผลลัพธ์อาจไม่ครบถ้วน" |

---

## 7. Discovery Engine (AI Search Orchestration)

### 7.1 Architecture Overview

The Discovery Engine is an AI-orchestrated, multi-source lookup pipeline. An LLM (orchestrator) plans and sequences source queries based on VIN structure, market hint, and prior source responses. The orchestrator does **not** generate vehicle facts — it routes requests, interprets source responses, and delegates normalization to a synthesis layer.

```
VIN Input
   │
   ▼
[Validator & Normalizer]
   │
   ▼
[Cache Layer] ──hit──► Return cached profile
   │ miss
   ▼
[Orchestrator (LLM)] ◄──────────────────────────────┐
   │  Plans source sequence based on WMI + market    │
   ▼                                                 │
[Source Dispatcher] ─── Tier-1 sources ─────────────┤
   │                 ─── Tier-2 sources ─────────────┤
   │                 ─── Tier-3 sources ─────────────┤
   │                                                 │
   ▼                                                 │
[Response Normalizer] ── maps source schema to canonical │
   │                                                 │
   ▼                                                 │
[Conflict Resolver] ── resolves field disagreements  │
   │                                                 │
   ▼                                                 │
[Confidence Scorer] ── scores per field per source   │
   │                                                 │
   ▼                                                 │
[Profile Assembler] ── builds canonical profile      │
   │                                                 │
   ├── profile_tier = rich? ──► Stop                │
   ├── all sources exhausted? ─► Stop               │
   ├── global timeout? ─────────► Stop              │
   └── else ────────────────────────────────────────┘
         (continue with next strategy)
   │
   ▼
[Cache Write] ── store result
   │
   ▼
[Return to API / Job Queue]
```

### 7.2 Source Types and Priority Tiers

| Tier | Source Type | Examples | Data Provided | Legal Model | SEA-4 Coverage |
|------|-------------|----------|---------------|-------------|----------------|
| 1 | Official government VIN / registration databases | NHTSA VPIC (US WMIs, free API), Thai DLT (licensed), JPJ Malaysia (licensed), LTA Singapore (licensed), Vietnam DRVN (licensed) | Make/model/year, registration status, owner count | Licensed / Free API | VINs assembled in or registered in respective market |
| 1 | OEM VIN decoders | Toyota VIN check, Honda VIN lookup, Nissan decoder, Isuzu, Mitsubishi, Mercedes-Benz, BMW, Ford (public OEM portals) | Trim, engine, colour, plant, build specs | Public scrape with ToS review → prefer licensed feed | Global WMIs for major brands |
| 2 | Licensed commercial history databases | CARFAX International, Experian AutoCheck, HPI Check (UK/EU), regional equivalents | Title status, accident records, odometer, theft, service records | Licensed — **must procure before launch** | Coverage varies; stronger in US/EU, growing in SEA |
| 2 | Recall databases | NHTSA Recalls API (free), ESTI EU, manufacturer recall portals, TISI Thailand recall | Open recalls, remedy status | Free government APIs | NHTSA covers US-market vehicles; TISI for TH-registered |
| 3 | Market listing aggregators | One2Car (TH), Kaidee (TH), Mudah (MY), Carousell (SG, MY), Chotot (VN), SGCarMart (SG) | Listing prices, odometer from ads, condition grades, photos | Licensed data partnership / public structured data (review ToS per site) | Strong SEA-4 coverage |
| 3 | Auction result databases | Copart, IAAI (for US-origin vehicles), local auction houses (licensed feeds) | Auction prices, condition grades, damage disclosures | Licensed | US-origin strong; SEA auction data scarce at MVP |
| 3 | Spec aggregators / review databases | Edmund's API, CarQuery API (free), NHTSA product database, WheelsAsia | Detailed specs, dimensions, fuel economy, safety ratings | Free API / Licensed | Global for major brands; limited for SEA local variants |

**Assumption A2 — No data provider contracts exist.** The tier-2 licensed sources require procurement agreements before MVP launch. The system MUST be architected to gracefully degrade if tier-2 sources are absent (tier-1 and tier-3 sources produce a "standard" profile).

### 7.3 Query Strategies (Ordered)

When a strategy produces a rich profile, the engine STOPS. Strategies execute in order.

| Strategy | Trigger | Description |
|----------|---------|-------------|
| S-1: Full VIN decode | Every lookup | Query all tier-1 and tier-2 sources with complete 17-char VIN |
| S-2: OEM-specific decode | WMI matches known OEM | Route to manufacturer-specific decoder endpoint; often returns trim and build options unavailable from generic sources |
| S-3: WMI + VDS partial match | S-1 returns identity only | First 11 chars (WMI+VDS) encode model family; query spec aggregators for all trims of that family and attempt to narrow by VIS range |
| S-4: Make/Model/Year inference | S-1–S-3 return identity but no specs | Use decoded make/model/year from WMI to query spec databases; return all trims with "inferred" flag; confidence ≤ 0.5 |
| S-5: Market listing cross-reference | All above complete; market hints needed | Search listing aggregators for VIN-exact matches; extract listing data (mileage, price, seller-disclosed specs) |
| S-6: Recall lookup (parallel) | Always, parallel with S-1 | Query recall databases independently; does not block profile completion |

### 7.4 Retry Policy

| Parameter | Value | Rationale |
|-----------|-------|-----------|
| Max retries per source | 3 | Handles transient errors without over-spending |
| Backoff intervals | 500 ms → 1 s → 2 s | Exponential; avoids rate-limit cascades |
| Per-source timeout | 8 s | Prevents single slow source from blocking the pipeline |
| Global job timeout | 30 s | User experience limit; partial result returned if timeout reached |
| Source priority order | Tier-1 first, then Tier-2, then Tier-3 | Authoritative sources first; market data last |
| Stop condition: rich profile | ≥ 80% of required fields with confidence ≥ 0.7 | "Rich" threshold; configurable per operator |
| Stop condition: source exhaustion | All configured sources attempted | Every source tried exactly once (plus retries) |
| Stop condition: timeout | 30 s wall clock from job start | Hard limit; partial profile returned |

### 7.5 Anti-Hallucination Controls

| Control | Implementation | Test |
|---------|---------------|------|
| Source-grounded synthesis | AI synthesizer receives only actual source payloads; no world-knowledge prompting for specs | QA: red-team prompts requesting invented specs must be rejected |
| Mandatory source attribution | Synthesizer MUST include `sources` array for every non-null field | Automated: reject any response with non-null field and empty sources array |
| Confidence capping for inferences | Fields inferred without direct source evidence: confidence ≤ 0.50; labelled "inferred" | Automated: assert confidence ≤ 0.50 for all inferred fields |
| "Unknown" over "not found" fallacy | When data is absent, field is `null` + `data_available: false`; never a plausible guess | QA test set of VINs with known-missing fields; verify null returned |
| Conflict resolution transparency | When sources disagree, the higher-confidence source wins; both listed; discrepancy flag set | Automated: if source_a.engine ≠ source_b.engine, discrepancy: true in response |
| No plate / registration speculation | Engine does not infer or guess registration plates, owner names, or insurance policy details | Automated: PII fields blocked from synthesis output |
| AI system prompt version-pinned | Synthesizer prompt stored in version control; changes require peer review | CI: synthesizer prompt hash in deployment artifact |

---

## 8. Data Model & Canonical Vehicle Profile

### 8.1 Identity Group

| Field | Type | Required | Notes |
|-------|------|----------|-------|
| `vin` | string(17) | Yes | Normalized, validated |
| `wmi` | string(3) | Yes | Positions 1–3 |
| `vds` | string(6) | Yes | Positions 4–9 |
| `vis` | string(8) | Yes | Positions 10–17 |
| `make` | string | Yes | e.g., "Toyota" |
| `manufacturer` | string | Yes | Legal entity name, e.g., "Toyota Motor Thailand Co., Ltd." |
| `model` | string | Yes | e.g., "Hilux Vigo" |
| `model_year` | integer | Yes | Four-digit year |
| `trim` | string | No | e.g., "G 4x4 Double Cab" |
| `body_style` | string | No | sedan / suv / pickup / hatchback / wagon / van / truck / bus / motorcycle / other |
| `doors` | integer | No | Null for motorcycles, trucks |
| `country_of_manufacture` | string | Yes | ISO 3166-1 alpha-2 |
| `plant_code` | string | No | Single char; plant identifier |
| `non_standard_vin` | boolean | Yes | True for pre-1981 or non-17-char |

### 8.2 Specifications Group

| Field | Type | Required | Notes |
|-------|------|----------|-------|
| `engine_type` | enum | No | ICE / BEV / HEV / PHEV / MHEV / FCEV |
| `engine_fuel_type` | enum | No | petrol / diesel / electric / lpg / hydrogen / ethanol |
| `engine_displacement_cc` | integer | No | Null for EVs |
| `engine_cylinders` | integer | No | Null for EVs / Wankel noted |
| `engine_configuration` | enum | No | inline / v / flat / rotary / single / other |
| `horsepower_bhp` | integer | No | At crankshaft |
| `torque_nm` | integer | No | |
| `transmission_type` | enum | No | manual / automatic / cvt / dct / amt / single-speed |
| `transmission_speeds` | integer | No | Null for CVT / single-speed |
| `drivetrain` | enum | No | fwd / rwd / awd / 4wd |
| `kerb_weight_kg` | integer | No | |
| `gross_vehicle_weight_kg` | integer | No | |
| `wheelbase_mm` | integer | No | |
| `length_mm` | integer | No | |
| `seating_capacity` | integer | No | |
| `cargo_volume_l` | integer | No | |
| `fuel_tank_capacity_l` | float | No | Null for BEV |
| `ev_battery_capacity_kwh` | float | No | Null for ICE |
| `ev_range_km` | integer | No | WLTP or manufacturer-claimed; source noted |
| `fuel_economy_l_per_100km` | float | No | Combined; null for BEV |

### 8.3 History Signals Group

| Field | Type | Required | Notes |
|-------|------|----------|-------|
| `title_status` | enum | No | clean / salvage / rebuilt / flood / lemon / unknown |
| `title_status_confidence` | float | No | 0.0–1.0 |
| `reported_accidents` | integer | No | Null = no data; 0 = confirmed clean |
| `airbag_deployed` | boolean | No | Null = unknown |
| `odometer_readings` | array | No | `[{date, km, source}]` — multiple records from different check-ins |
| `theft_record` | boolean | No | Null = unknown |
| `recall_count` | integer | No | Total recalls ever issued |
| `open_recalls` | array | No | `[{campaign_id, description, status, remedy_available, source}]` |
| `service_records_count` | integer | No | Null = unknown; 0 = confirmed none |
| `last_service_date` | date | No | |
| `previous_owners_count` | integer | No | Null = unknown |
| `export_import_flag` | boolean | No | True if vehicle crossed international borders |
| `market_of_origin` | string | No | ISO 3166-1 alpha-2; market where vehicle was originally sold |
| `tamper_signal` | boolean | Yes | True if check digit mismatch or WMI inconsistency detected |
| `discrepancy_flag` | boolean | Yes | True if sources disagree on any identity field |

### 8.4 Market Hints Group

| Field | Type | Required | Notes |
|-------|------|----------|-------|
| `regional_listing_prices` | array | No | `[{market, currency, price_min, price_max, date_range, sample_size, source}]` |
| `auction_results` | array | No | `[{date, price, currency, grade, condition_notes, source}]` |
| `average_days_to_sell` | integer | No | Rolling 90-day average from listing aggregator |
| `depreciation_rate_annual_pct` | float | No | Based on market data; labelled "estimated" |

### 8.5 Media Group

| Field | Type | Required | Notes |
|-------|------|----------|-------|
| `representative_images` | array | No | `[{url, source, type: exterior/interior/engine/vin_plate, licence_ok: boolean}]` |

**Note:** Images from listing sites MUST only be included if the data-sharing agreement permits. URLs MUST be served via a proxy to avoid hotlinking violations; no third-party image URLs exposed directly to end users.

### 8.6 Metadata Group

| Field | Type | Required | Notes |
|-------|------|----------|-------|
| `result_id` | UUID | Yes | |
| `lookup_id` | UUID | Yes | Ties result to originating job |
| `profile_tier` | enum | Yes | rich / standard / sparse / not_found |
| `overall_confidence` | float | Yes | 0.0–1.0; weighted average across identity + specs + history |
| `data_completeness_pct` | float | Yes | Percentage of non-null required + optional fields |
| `sources_queried` | array | Yes | All source IDs attempted |
| `sources_successful` | array | Yes | Sources that returned usable data |
| `sources_skipped` | array | Yes | Sources skipped due to timeout or error |
| `stop_reason` | enum | Yes | rich_profile / sources_exhausted / timeout |
| `lookup_timestamp` | ISO 8601 | Yes | |
| `ttl_seconds` | integer | Yes | Seconds until cached result expires |
| `market_hint_applied` | string | No | Market hint provided by user |
| `non_standard_vin` | boolean | Yes | |
| `seller_supplement_requested` | boolean | Yes | True if sparse/not_found and manual entry prompted |

---

## 9. API Contract (High-Level)

### 9.1 Base URL

`https://api.viniq.example.com/v1`  
All endpoints require TLS. Authentication via Bearer token (JWT) for registered users; anonymous rate-limited tier for public access.

### 9.2 Endpoints

#### `POST /vin/lookup` — Initiate Lookup

**Request**
```json
{
  "vin": "TMLBB3BE50A123456",
  "market_hint": "TH",
  "requester_role": "buyer",
  "options": {
    "depth": "standard",
    "include_market_pricing": true,
    "include_history_signals": true,
    "include_recalls": true
  }
}
```

**Response — Cache Hit (200 OK)**
```json
{
  "status": "complete",
  "cached": true,
  "result_id": "res_abc123",
  "data": { "...canonical profile..." }
}
```

**Response — Cache Miss (202 Accepted)**
```json
{
  "status": "pending",
  "job_id": "job_xyz789",
  "estimated_seconds": 12,
  "poll_url": "/v1/vin/jobs/job_xyz789"
}
```

**Response — Validation Error (400 Bad Request)**
```json
{
  "error": "validation_failed",
  "field": "vin",
  "code": "CHECK_DIGIT_MISMATCH",
  "message": "The VIN check digit does not match. Please re-enter carefully.",
  "vin_normalized": "TMLBB3BE50A123456"
}
```

---

#### `GET /vin/jobs/{job_id}` — Poll Job Status

**Response — In Progress (200 OK)**
```json
{
  "job_id": "job_xyz789",
  "status": "processing",
  "progress": {
    "sources_attempted": 3,
    "sources_total": 7,
    "current_strategy": "s3_partial_match",
    "elapsed_ms": 8200
  },
  "partial_data": {
    "identity": { "...identity fields available so far..." }
  }
}
```

**Response — Complete (200 OK)**
```json
{
  "job_id": "job_xyz789",
  "status": "complete",
  "result_id": "res_abc123",
  "data": { "...canonical profile..." }
}
```

**Response — Not Found (200 OK)**
```json
{
  "job_id": "job_xyz789",
  "status": "not_found",
  "stop_reason": "sources_exhausted",
  "partial_data": {
    "identity": { "make": "Ford", "model_year": 2013, "country_of_manufacture": "MX" }
  },
  "user_message": {
    "en": "We could not find detailed data for this VIN after searching 7 sources. This may be an uncommon import or a pre-database vehicle.",
    "th": "ไม่พบข้อมูลสำหรับ VIN นี้หลังจากค้นหาจาก 7 แหล่ง อาจเป็นรถนำเข้าหรือรถรุ่นเก่า"
  },
  "recommended_actions": ["request_physical_docs", "seller_supplement_form"]
}
```

---

#### `GET /vin/validate` — Validate Only (No Lookup)

**Request:** `GET /vin/validate?vin=TMLBB3BE50A123456&market=TH`

**Response (200 OK)**
```json
{
  "valid": true,
  "normalized": "TMLBB3BE50A123456",
  "check_digit_valid": true,
  "check_digit_advisory_only": false,
  "wmi": "TML",
  "decoded_manufacturer": "Toyota Motor Thailand Co., Ltd.",
  "decoded_country_of_manufacture": "TH",
  "model_year_candidates": [2010],
  "non_standard_vin": false
}
```

---

#### `GET /vin/results/{result_id}` — Retrieve Stored Result

Returns a previously completed result by ID. Respects TTL; returns 404 after expiry.

---

### 9.3 Async Job Pattern

For lookups not satisfied from cache:

1. Client POSTs to `/vin/lookup` → receives `202 + job_id + estimated_seconds`
2. Client polls `GET /vin/jobs/{job_id}` every 2 s
3. On status = `processing`: render partial data if available
4. On status = `complete | not_found | failed`: consume final result
5. Webhook alternative (Phase 2): client registers callback URL; backend POSTs result on completion

**Polling backoff:** Client SHOULD apply backoff after 10 s (poll every 2 s for first 10 s, then every 5 s).

---

### 9.4 Rate Limits

| Tier | Lookups / hour | Validate calls / min | Notes |
|------|---------------|----------------------|-------|
| Anonymous | 5 | 30 | IP-based; CAPTCHA after 3 |
| Authenticated (free) | 20 | 60 | JWT; email verification required |
| Authenticated (paid) | 200 | 200 | Stripe subscription |
| Dealer API key | 1000 | 1000 | Contractual SLA |

---

## 10. UI/UX Requirements

### 10.1 VIN Entry Form

- Single prominent text input, labelled "Vehicle Identification Number (VIN)"
- Placeholder: `e.g. TMLBB3BE50A123456`
- Auto-uppercase as user types
- Character counter (e.g., "12/17")
- Inline real-time validation: character set check fires on every keystroke; check digit fires on full 17 chars
- Market selector (dropdown: Thailand / Malaysia / Singapore / Vietnam / Other) — optional, defaults to auto-detect
- Role selector (Buyer / Seller / Dealer) — determines result view; defaults to Buyer
- "Search" CTA button; disabled until VIN passes format check
- Secondary link: "Where do I find my VIN?" — tooltip / modal with diagram showing dashboard, door jamb, and engine bay locations
- Accessible: label associations, ARIA live region for error messages, keyboard-navigable

### 10.2 Loading State

- Immediate transition from form to results skeleton on submit
- Progress indicator showing source discovery stages: "Decoding VIN… → Checking registries… → Fetching history… → Checking recalls…"
- Estimated time remaining displayed
- Partial results render as sections become available (identity first, then specs, then history, then market)
- Cancel button available; partial result preserved if user cancels after first partial

### 10.3 Results Layout — Progressive Disclosure

**Section order (rendered as cards, in order):**

1. **Vehicle Identity Card** — Make, Model, Year, Trim, Body Style, Country of Manufacture; confidence badge; "Verified by [N] sources"
2. **Buyer Summary Card** (buyer/dealer role only) — Title Status (large coloured badge: green/amber/red), Open Recalls (count + expandable list), Reported Accidents, Theft Record
3. **Specifications Card** — Engine, Transmission, Drivetrain, Power, Weight, dimensions; expandable for full spec table
4. **History Timeline** (if data available) — Odometer readings, service record count, previous owners; source badges on each entry
5. **Market Pricing Card** — Price range per market (bar chart or range slider); avg days to sell; data age shown
6. **Seller Listing Helper** (seller role only) — Pre-filled listing fields; missing-field prompts; "Copy to clipboard" for spec block
7. **Not Found / Incomplete Banner** — Displayed at top if profile_tier = sparse or not_found; clear explanation and next steps

### 10.4 Confidence & Attribution UI

- Each card has a "Data Sources" expandable footer listing source names and query timestamps
- Per-field confidence shown as a small icon: ✓ (≥ 0.8), ~ (0.5–0.79), ? (< 0.5), — (null/unknown)
- "Inferred" label on any field with `data_available: false` but value synthesized from partial evidence
- Tamper signal warning displayed as a prominent amber banner if `tamper_signal: true`

### 10.5 Empty / Not-Found State

- Clear, non-technical explanation: "We searched [N] databases and couldn't find this vehicle. This is uncommon for vehicles registered in Thailand, Malaysia, Singapore, or Vietnam after 2005."
- Suggested actions:
  - For sellers: "Add your vehicle details manually" (opens supplement form)
  - For buyers: "Ask the seller for a physical logbook, service records, and title documents" and links to official government registry check per market
- Partial identity (make/year decoded from WMI) shown even in not-found state

### 10.6 Seller Supplement Form

- Pre-populated from VIN-decoded fields (read-only)
- Editable fields: Trim, Color (exterior/interior), Engine, Transmission, Odometer (km), Condition (1–5), Number of Owners, Has Service History (yes/no), Known Issues (free text)
- File upload: service records, title document (images or PDF); stored securely, not indexed
- Submitted data stored against VIN for this session; not merged into public profile without moderation (Phase 2)

---

## 11. Non-Functional Requirements

| ID | Requirement | Target | Measurement |
|----|-------------|--------|-------------|
| NFR-001 | Cached lookup response time | P95 < 500 ms | APM trace on cache hit path |
| NFR-002 | First partial result (identity) for new lookup | P95 < 5 s from job creation | APM trace on first progressive update |
| NFR-003 | Full lookup completion | P95 < 20 s; P99 < 30 s | APM trace on job complete |
| NFR-004 | API availability | ≥ 99.5% monthly | Uptime monitor; excludes planned maintenance windows |
| NFR-005 | Discovery engine source timeout | 8 s per source; engine continues on timeout | Log: sources_skipped populated for timed-out sources |
| NFR-006 | Concurrent lookup capacity (MVP) | 50 simultaneous jobs | Load test at 50 concurrent, P99 < 30 s |
| NFR-007 | Cache TTL — vehicle data | 24 hours default; configurable 1–72 h | Redis TTL assertion in integration test |
| NFR-008 | Cache TTL — market pricing | 1 hour (pricing changes frequently) | Separate cache key for market_hints |
| NFR-009 | Rate limiting | Enforced per §9.4 | 429 returned on breach; no silent pass-through |
| NFR-010 | Cost per lookup ceiling | Configurable max; default ≤ USD 0.50 / lookup (all sources combined) | Cost tracking per job; alert if ceiling breached |
| NFR-011 | Observability | 100% of lookups emit structured logs + traces; dashboards for success rate, source health, latency | Observability verified in staging |
| NFR-012 | Source health monitoring | Alert if any tier-1 source fails > 5% of requests over 5 min | PagerDuty / alert webhook |
| NFR-013 | Data residency | PII and lookup logs stored in SEA region (Singapore or Thailand AWS/GCP zone) | Infrastructure confirmed pre-launch |
| NFR-014 | Dependency isolation | Discovery engine failure MUST NOT crash VIN validator or UI | Circuit breaker on discovery engine; validator always returns synchronously |
| NFR-015 | Deployment | Zero-downtime deployments; blue-green or canary | Verified in CI/CD pipeline |

---

## 12. Security & Privacy

### 12.1 PII Classification

| Data Element | PII? | Treatment |
|--------------|------|-----------|
| VIN alone | No (vehicle identifier) | Can be logged; not PII under PDPA |
| VIN + name / plate | Yes (links vehicle to person) | MUST NOT be stored together; logs anonymised |
| User email (for account) | Yes | Stored encrypted; access-controlled |
| IP address | Quasi-PII | Hashed before logging; not retained > 30 days |
| Seller supplement text | Potentially yes (free text) | Scanned for PII patterns before storage |
| Vehicle images | No | Served via proxy; no metadata exposed |

### 12.2 Regulatory Compliance

| Regulation | Jurisdiction | Key Requirements | Implementation |
|------------|-------------|------------------|----------------|
| PDPA (Thailand B.E. 2562) | TH | Consent for personal data; right to erasure; DPA registration | Consent banner; erasure API; register with OCPD |
| PDPA (Malaysia 2010, 2024 amendment) | MY | Seven principles; cross-border transfer rules | Privacy notice; no transfer outside Asia without adequacy |
| PDPA (Singapore 2012, 2020 amendment) | SG | Notification; access; correction; data breach notification 3-day | Breach response playbook; notification API |
| Vietnam Cybersecurity Law + Decree 13/2023 | VN | Data localisation for Vietnamese users; DPC registration | VN-resident node or compliant CDN; legal counsel required |
| GDPR (if EU users access) | EU | Lawful basis; DPO if required; SCCs for transfer | Geo-flag EU traffic; counsel review before EU launch |

### 12.3 Data Retention

| Data Type | Retention Period | Deletion Mechanism |
|-----------|-----------------|-------------------|
| Anonymous lookup result (cached) | 24 h (standard); 1 h (market pricing) | Automatic TTL eviction from cache |
| Authenticated user lookup history | 90 days rolling | User-triggered erasure + automated 90-day cron |
| Seller supplement data | 180 days from submission or until listing deleted | User-triggered erasure |
| Audit logs (lookup metadata, no PII) | 1 year | Automated archival then deletion |
| Security / access logs | 90 days | Automated |
| Billing records | 7 years | Legal obligation; finance system |

### 12.4 Source Data Legal Requirements

- **MUST NOT** scrape any source that explicitly prohibits scraping in its ToS without a licensed data agreement.
- **MUST NOT** purchase or query title/registration data that requires regulatory authorisation (e.g., DMV data in Thailand) without DLT licensing agreement.
- **MUST** maintain a source registry documenting: source name, data type, legal basis (API ToS / license agreement / public data), license expiry date, rate limits, data deletion obligations.
- **MUST** remove data from cache immediately if a licensed source terminates the agreement or issues a takedown request.
- Plate-to-VIN lookup: **MUST NOT** be implemented without per-market legal review and explicit user opt-in with stated purpose.

### 12.5 Security Controls

- All API traffic: TLS 1.2+ enforced; TLS 1.3 preferred
- Authentication: JWT (RS256); token expiry 1 hour; refresh token 30 days
- Secrets management: API keys for data sources stored in secrets manager (AWS Secrets Manager / GCP Secret Manager); never in env files or source code
- Input sanitisation: VIN and all user inputs sanitised before any downstream query; no dynamic SQL or shell interpolation
- OWASP Top 10 addressed: parameterised queries, CSP headers, CORS whitelist, rate limiting, dependency scanning in CI
- Penetration test: MUST be completed before MVP public launch
- Bug bounty: SHOULD launch with responsible disclosure policy at MVP

---

## 13. Trust & Safety

### 13.1 VIN Integrity Signals

| Signal | Detection Method | UI Treatment |
|--------|-----------------|--------------|
| Check digit mismatch | Computed vs provided (§6.3) | Hard block on US VINs; amber warning on others |
| WMI not in official ISO database | Query against WMI reference table | Yellow advisory: "Manufacturer not recognized" |
| WMI vs declared make mismatch | Compare WMI-decoded make vs user-stated make (if provided) | Orange warning: "VIN make does not match claimed make" |
| VIN appears on NICB/Interpol stolen vehicle database | Query licensed database (NICB API or equivalent) | Red alert: "This VIN has been reported stolen. Do not purchase without official verification." |
| Odometer rollback | Decreasing odometer across multiple service records | Amber warning in history section |
| Duplicate VIN in listings | Internal deduplication across listing-aggregator data | Flag: "Multiple listings found with this VIN in different markets" |

### 13.2 Title and History Flags

| Flag | Source | Display |
|------|--------|---------|
| Salvage title | Licensed title database | Red badge: "SALVAGE" |
| Rebuilt/reconstructed title | Licensed title database | Orange badge: "REBUILT" |
| Flood damage | Licensed title database / insurance | Orange badge: "FLOOD DAMAGE REPORTED" |
| Lemon law buyback | Licensed title database (US-origin vehicles) | Orange badge: "LEMON BUYBACK" |
| Total loss (insurance) | Licensed title database | Red badge: "TOTAL LOSS" |
| Export / grey import | WMI + registration data | Blue info badge: "IMPORTED VEHICLE" |

### 13.3 Seller Fraud Signals (Platform-Level, Phase 2)

- Multiple listings with same VIN but different sellers: flag for manual review
- VIN photo submitted by seller vs VIN in profile: OCR match check
- Listing price significantly below market range: flag for review
- These signals are for internal moderation, not displayed to buyers.

### 13.4 Disclaimer Requirements

Every result page MUST display:
> "This report is generated from third-party data sources and is provided for informational purposes only. [Platform name] does not guarantee accuracy or completeness. Always verify vehicle history with official government registries before purchase."

Thai language equivalent MUST be displayed on TH-market pages.

---

## 14. Success Metrics & KPIs

### 14.1 Core Product KPIs

| Metric | MVP Target | Phase 2 Target | Measurement |
|--------|-----------|---------------|-------------|
| Lookup success rate (rich + standard profile) | ≥ 70% | ≥ 85% | (complete + standard jobs) / total jobs |
| Not-found rate | ≤ 20% | ≤ 10% | not_found jobs / total jobs |
| Time to first partial result | P95 < 5 s | P95 < 3 s | APM trace |
| Full lookup completion time | P95 < 20 s | P95 < 15 s | APM trace |
| Data completeness score | Avg ≥ 55% of fields populated | Avg ≥ 70% | data_completeness_pct averaged |
| Sources per successful lookup | Avg ≥ 3 | Avg ≥ 5 | sources_successful.length averaged |
| Cache hit rate | ≥ 30% at 30 days post-launch | ≥ 50% | cache hits / total lookups |
| Source error rate (per source) | ≤ 10% per source | ≤ 5% | source errors / source queries |

### 14.2 User Experience KPIs

| Metric | Target | Measurement |
|--------|--------|-------------|
| Seller task completion rate | ≥ 65% (VIN → listing draft) | Funnel analytics |
| Buyer report view rate | ≥ 70% of lookups result in full scroll | Scroll depth analytics |
| Supplement form submission rate (sparse/not-found) | ≥ 40% of prompted users complete it | Form submit / form shown |
| User satisfaction (NPS or 5-star) | ≥ +30 NPS or ≥ 4.0/5.0 star | In-app survey post-lookup |
| Bounce rate on loading screen | ≤ 15% | Analytics: left before first partial result |

### 14.3 Business KPIs

| Metric | MVP Target | Notes |
|--------|-----------|-------|
| Monthly active lookups | 5,000 at month 3 | Pilot metric |
| Registered users | 1,000 at month 3 | |
| Cost per lookup (all-in) | ≤ USD 0.50 | Source API fees + AI inference + infra |
| Source licensing cost as % of revenue | ≤ 40% | Budget guardrail |

---

## 15. Roadmap — MVP vs Phase 2 vs Phase 3

### MVP (Months 1–4)

**Theme:** Core VIN Intelligence — search until found, role-specific views, anti-hallucination.

| Feature | Notes |
|---------|-------|
| VIN entry form with full validation (§6) | All format rules, check digit, normalization |
| Async lookup job (§9) | 202 → poll pattern |
| Discovery engine: 5 sources (NHTSA VPIC, CARQUERY, 2 OEM decoders, 1 market listing aggregator) | Tier-1 + Tier-3; tier-2 licensed pending procurement |
| AI synthesizer with confidence scoring and source attribution | Anti-hallucination controls in place |
| Recall lookup (NHTSA parallel) | |
| Canonical profile: identity + specs + recall + basic history (title status if licensed source available) | |
| Buyer view and Seller view | Role-specific CTA |
| Not-found handling + seller supplement form | |
| Partial result / sparse profile state | |
| Caching (24 h) | |
| Rate limiting (§9.4) | |
| PDPA-compliant data handling for SEA-4 markets | |
| Observability: structured logs, traces, source health dashboards | |
| Pen test completed | |

**MVP explicitly excludes:** Market pricing (unless licensing procured early), plate-to-VIN, bulk lookup, PDF export, accounts/saved VINs.

---

### Phase 2 (Months 5–9)

**Theme:** Market Intelligence, Dealer Tools, Expanded Coverage.

| Feature | Notes |
|---------|-------|
| 10+ source integrations including tier-2 licensed history DB | Procurement in parallel with MVP |
| Market pricing intelligence (§8.4) | SEA-4 listing aggregator partnerships |
| Auction result integration | |
| Dealer dashboard: multi-VIN queue, saved results, team accounts | |
| Bulk VIN upload (CSV, max 100 VINs/batch) | |
| Plate-to-VIN (TH, SG only pending legal review) | Opt-in, logged, purpose-limited |
| VIN camera scan (mobile browser OCR) | |
| Webhook for async result delivery | |
| Saved VINs / watchlist with price-change alerts | |
| PDF report export | |
| Email notification on lookup complete | |
| Seller supplement data moderation → published to profile | |
| Mobile-optimised UI pass | |

---

### Phase 3 (Months 10–18)

**Theme:** Platform & Monetisation.

| Feature | Notes |
|---------|-------|
| ML-based price prediction (make/model/year/trim/km/market) | Trained on aggregated listing data |
| B2B API key access and developer portal | Monetisation of lookup capability |
| Extended global market coverage (JP, KR, AU, EU) | WMI and source expansion |
| Insurance partner integrations (informational only) | |
| Lender / financing partner integrations (informational only) | |
| White-label / embedded widget | |
| Admin moderation dashboard | |
| A/B testing framework for result UI | |

---

## 16. Risks, Assumptions, Dependencies

### Risks

| # | Risk | Likelihood | Impact | Mitigation |
|---|------|-----------|--------|-----------|
| R-1 | Tier-2 licensed data provider contracts not procured by MVP | High | High | MVP scoped to tier-1/tier-3 sources only; success rate target adjusted accordingly; procurement tracked as critical dependency |
| R-2 | Government registry APIs (DLT, JPJ, LTA) not available or too restricted | Medium | High | Fall back to OEM decoders + spec aggregators; lobby via industry association in Phase 2 |
| R-3 | Key OEM source changes structure or blocks queries | Medium | Medium | Abstracted source adapter pattern; failover to alternative decoder; monitoring alerts |
| R-4 | AI synthesizer hallucinates specs for obscure makes | Low | High | Anti-hallucination controls (§7.5); red-team QA before launch; confidence capping |
| R-5 | Scraping claims from listing aggregators without licensing | High | High | Zero unauthorised scraping policy; all sources require ToS review or licensed API before integration |
| R-6 | PDPA compliance gap (Vietnam data localisation) | Medium | High | Legal counsel engaged for VN before launch; VN may launch 1 sprint later than TH/SG/MY |
| R-7 | Discovery engine cost exceeds budget at scale | Medium | Medium | Per-lookup cost ceiling (§11 NFR-010); source cost tracking; cheap sources queried first |
| R-8 | VIN coverage for SEA-regional makes (Proton, Perodua, Isuzu Thailand) is low | High | Medium | Prioritise OEM decoder integration for regional makes in MVP sprint 2 |
| R-9 | Poor cache hit rate → high cost in early months | Medium | Medium | Seed cache with common SEA-4 makes/models pre-launch using sample VIN lists |
| R-10 | Competitive platform launches similar product | Low | Medium | Speed to market advantage; differentiate on SEA-4 data depth |

### Assumptions

| ID | Assumption |
|----|-----------|
| A-1 | No data provider contracts exist at project start |
| A-2 | Platform will initially operate as a lookup service, not a marketplace with listings (listings are a separate future product) |
| A-3 | NHTSA VPIC API (free, US government) will remain available and rate-limit-permissive |
| A-4 | CarQuery API remains available under its current free tier for spec data |
| A-5 | SEA-4 listing sites (One2Car, Mudah, Carousell, SGCarMart, Chotot) will engage in data partnership discussions |
| A-6 | AI inference cost (LLM orchestration + synthesis) remains ≤ USD 0.10 per lookup |
| A-7 | The engineering team has ≥ 4 backend engineers and 2 frontend engineers available for MVP |
| A-8 | Thailand is the highest-priority market; TH localisation (Thai language, THB pricing) ships at MVP |

### Dependencies

| Dependency | Owner | Required By | Blocking? |
|------------|-------|-------------|-----------|
| Tier-2 history database licensing (e.g., CARFAX International) | Business Dev | Phase 2 launch | No (MVP scoped without) |
| DLT (Thailand) API access | Business Dev / Legal | Phase 2 | No |
| JPJ (Malaysia) API access | Business Dev / Legal | Phase 2 | No |
| LTA (Singapore) API access | Business Dev / Legal | Phase 2 | No |
| SEA listing aggregator data partnerships | Business Dev | Phase 2 | No |
| Legal review: Vietnam data localisation | Legal | VN MVP | Yes (VN blocked until resolved) |
| Legal review: plate-to-VIN legality per market | Legal | Phase 2 plate feature | Yes |
| Penetration test | Security vendor | MVP public launch | Yes |
| OCPD registration (Thailand PDPA) | Legal / DPO | MVP public launch | Yes |
| Cloud infrastructure provisioned in SEA region | DevOps | MVP | Yes |

---

## 17. Open Questions

| # | Question | Blocks MVP? | Notes |
|---|----------|------------|-------|
| OQ-1 | Which AI model provider will be used for orchestration/synthesis? (Anthropic Claude, OpenAI GPT-4, etc.) What is the cost model and rate limit? | **Yes** | Determines per-lookup cost; affects NFR-010 |
| OQ-2 | Will the platform have user accounts at MVP, or is lookup anonymous-only? | **Yes** | Affects rate limiting, saved results, and PDPA consent flow |
| OQ-3 | What is the commercial model at MVP? (Free tier + paid, B2B only, dealer subscription?) | **Yes** | Affects rate limits, API key design, and billing integration |
| OQ-4 | Has the DLT (Thailand) API been evaluated for availability and licensing terms? | **Yes** | Highest-priority source for TH-registered vehicles |
| OQ-5 | Is CARFAX International available for SEA markets? If not, which tier-2 history provider covers SEA? | **Yes** (for history signals) | Without this, title status = "unknown" for most SEA VINs at MVP |
| OQ-6 | What is the target language set at MVP? Thai + English only, or also Malay, Vietnamese, Chinese? | No | Affects i18n scope and content budget |
| OQ-7 | Are there existing relationships with any SEA listing aggregators for structured data access? | No | Affects Phase 2 timeline |
| OQ-8 | What is the policy for user-submitted corrections to vehicle data? Will corrections be published? | No | Affects data governance design |
| OQ-9 | Will the seller supplement form data be retained and used to improve source coverage? | No | Affects data model and retention policy |
| OQ-10 | How will the platform handle vehicles registered in one SEA country but looked up from another? (e.g., Thai-registered car searched from SG) | No | Affects market hint logic and pricing display |
| OQ-11 | Is EV data (battery capacity, range) a priority for MVP given growing EV adoption in TH/SG? | No | Affects OEM decoder prioritisation |
| OQ-12 | Will there be a moderation workflow for flagged VINs (tamper signal, stolen flag)? Who owns it? | No | Affects ops headcount and Trust & Safety process |
| OQ-13 | What is the disaster recovery objective (RTO/RPO)? | No | Affects infrastructure architecture |
| OQ-14 | Should lookups for commercial vehicles (trucks, buses, motorcycles) be supported at MVP, or passenger cars only? | No | Affects WMI coverage and source selection |
| OQ-15 | Who owns the source registry and licensing tracker operationally? | No | Affects ops and compliance process ownership |

---

## 18. Appendix

### A. VIN Lookup Sequence Diagram (Mermaid)

```mermaid
sequenceDiagram
    actor User
    participant UI as Web UI
    participant GW as API Gateway
    participant VS as VIN Service
    participant Cache as Cache (Redis)
    participant JQ as Job Queue
    participant DE as Discovery Engine
    participant Orch as AI Orchestrator
    participant S1 as Source: NHTSA VPIC
    participant S2 as Source: OEM Decoder
    participant S3 as Source: History DB
    participant S4 as Source: Recall API
    participant S5 as Source: Listing Aggregator
    participant Synth as AI Synthesizer

    User->>UI: Enter VIN + market hint + role
    UI->>UI: Client-side format validation (instant)
    alt Invalid format
        UI-->>User: Inline error (no API call)
    else Valid format
        UI->>GW: POST /v1/vin/lookup
        GW->>VS: Normalize + validate VIN
        VS->>Cache: Check cache hit?
        alt Cache hit
            Cache-->>VS: Cached canonical profile
            VS-->>GW: 200 OK + result
            GW-->>UI: Immediate full result
            UI-->>User: Display profile
        else Cache miss
            VS->>JQ: Enqueue lookup job
            JQ-->>VS: job_id
            VS-->>GW: 202 Accepted + job_id
            GW-->>UI: job_id + poll_url + estimated_seconds
            UI->>UI: Show loading skeleton
            par Strategy S-1: Full VIN decode
                JQ->>DE: Start job
                DE->>Orch: Plan source sequence for WMI + market
                Orch-->>DE: Source plan [S1, S2, S3, S4, S5]
                DE->>S1: Query full VIN (NHTSA VPIC)
                S1-->>DE: Identity + model year data
                DE->>S2: Query full VIN (OEM decoder)
                S2-->>DE: Trim + build specs
            and Strategy S-6: Recall lookup (parallel)
                DE->>S4: Query full VIN (Recall API)
                S4-->>DE: Open recall list
            end
            DE->>S3: Query full VIN (History DB)
            S3-->>DE: Title status + accident count
            DE->>S5: Query VIN in listing data
            S5-->>DE: Market price range
            DE->>Synth: Normalize + merge all source responses
            Synth->>Synth: Resolve conflicts, score confidence, cite sources
            Synth-->>DE: Canonical profile + metadata
            DE->>Cache: Store result (TTL 24h)
            DE->>JQ: Mark job complete
            loop Client polls every 2s
                UI->>GW: GET /v1/vin/jobs/{job_id}
                GW-->>UI: status=processing + partial_data
                UI-->>User: Progressive partial result
            end
            UI->>GW: GET /v1/vin/jobs/{job_id}
            GW-->>UI: status=complete + result_id
            UI-->>User: Full canonical profile
        end
    end
```

---

### B. Sample JSON Responses

#### B.1 Rich Result

```json
{
  "result_id": "res_th_2026_a1b2c3",
  "lookup_id": "lkp_7f3b9c2a",
  "status": "complete",
  "profile_tier": "rich",
  "overall_confidence": 0.91,
  "data_completeness_pct": 87.5,
  "identity": {
    "vin": "TMLBB3BE50A123456",
    "wmi": "TML",
    "vds": "BB3BE5",
    "vis": "0A123456",
    "make": "Toyota",
    "manufacturer": "Toyota Motor Thailand Co., Ltd.",
    "model": "Hilux Vigo",
    "model_year": 2010,
    "trim": "G 4x4 Double Cab",
    "body_style": "pickup",
    "doors": 4,
    "country_of_manufacture": "TH",
    "plant_code": "G",
    "non_standard_vin": false,
    "confidence": 0.98,
    "sources": ["nhtsa_vpic", "toyota_th_decoder", "dlt_thailand"]
  },
  "specs": {
    "engine_type": "ICE",
    "engine_fuel_type": "diesel",
    "engine_displacement_cc": 2982,
    "engine_cylinders": 4,
    "engine_configuration": "inline",
    "horsepower_bhp": 163,
    "torque_nm": 343,
    "transmission_type": "automatic",
    "transmission_speeds": 5,
    "drivetrain": "4wd",
    "kerb_weight_kg": 1850,
    "gross_vehicle_weight_kg": 2850,
    "seating_capacity": 5,
    "fuel_economy_l_per_100km": 9.8,
    "confidence": 0.89,
    "sources": ["toyota_th_decoder", "carquery_api"]
  },
  "history_signals": {
    "title_status": "clean",
    "title_status_confidence": 0.76,
    "reported_accidents": 0,
    "airbag_deployed": false,
    "odometer_readings": [
      { "date": "2024-03-15", "km": 145000, "source": "service_record_db" },
      { "date": "2022-11-01", "km": 112000, "source": "listing_aggregator_th" }
    ],
    "theft_record": false,
    "recall_count": 1,
    "open_recalls": [
      {
        "campaign_id": "NHTSA-21V-123",
        "description": "Takata airbag inflator may rupture upon deployment",
        "status": "remedy_available",
        "remedy_available": true,
        "source": "nhtsa_recall_api"
      }
    ],
    "previous_owners_count": 2,
    "export_import_flag": false,
    "market_of_origin": "TH",
    "tamper_signal": false,
    "discrepancy_flag": false,
    "confidence": 0.82,
    "sources": ["licensed_history_db", "nhtsa_recall_api"]
  },
  "market_hints": {
    "regional_listing_prices": [
      {
        "market": "TH",
        "currency": "THB",
        "price_min": 380000,
        "price_max": 540000,
        "date_range": "2025-11-01/2026-05-01",
        "sample_size": 47,
        "source": "one2car_th"
      }
    ],
    "average_days_to_sell": 34,
    "depreciation_rate_annual_pct": 8.2,
    "confidence": 0.71,
    "sources": ["one2car_th"]
  },
  "metadata": {
    "lookup_timestamp": "2026-05-17T09:23:11+07:00",
    "sources_queried": ["nhtsa_vpic", "toyota_th_decoder", "dlt_thailand", "licensed_history_db", "nhtsa_recall_api", "carquery_api", "one2car_th"],
    "sources_successful": ["nhtsa_vpic", "toyota_th_decoder", "licensed_history_db", "nhtsa_recall_api", "carquery_api", "one2car_th"],
    "sources_skipped": ["dlt_thailand"],
    "stop_reason": "rich_profile",
    "ttl_seconds": 86400,
    "market_hint_applied": "TH",
    "non_standard_vin": false,
    "seller_supplement_requested": false
  }
}
```

#### B.2 Sparse Result

```json
{
  "result_id": "res_sg_2026_d4e5f6",
  "lookup_id": "lkp_9a2c1d4e",
  "status": "not_found",
  "profile_tier": "sparse",
  "overall_confidence": 0.38,
  "data_completeness_pct": 22.0,
  "identity": {
    "vin": "NM0LS7F78D546217",
    "wmi": "NM0",
    "vds": "LS7F78",
    "vis": "D546217",
    "make": "Ford",
    "manufacturer": "Ford Motor Company (Mexico)",
    "model": "Transit Connect",
    "model_year": 2013,
    "trim": null,
    "body_style": null,
    "doors": null,
    "country_of_manufacture": "MX",
    "plant_code": null,
    "non_standard_vin": false,
    "confidence": 0.64,
    "sources": ["nhtsa_vpic"]
  },
  "specs": {
    "engine_type": "ICE",
    "engine_fuel_type": "petrol",
    "engine_displacement_cc": null,
    "confidence": 0.28,
    "sources": ["nhtsa_vpic"],
    "note": "Partial spec decode only. Trim-level details unavailable for this market variant."
  },
  "history_signals": {
    "title_status": "unknown",
    "title_status_confidence": 0.0,
    "reported_accidents": null,
    "recall_count": null,
    "open_recalls": [],
    "tamper_signal": false,
    "discrepancy_flag": false,
    "confidence": 0.0,
    "sources": [],
    "note": "No history data found. Vehicle may be a grey-market import with no SEA registration records."
  },
  "market_hints": null,
  "seller_prompt": {
    "message_en": "We found limited data for this VIN after searching 7 sources. Please provide additional details to improve your listing.",
    "message_th": "พบข้อมูลจำกัดสำหรับ VIN นี้หลังค้นหาจาก 7 แหล่ง กรุณาเพิ่มข้อมูลเพื่อปรับปรุงประกาศของคุณ",
    "requested_fields": ["trim", "engine_displacement_cc", "transmission_type", "color_exterior", "odometer_km", "service_history_available"]
  },
  "buyer_advisory": {
    "message_en": "Limited vehicle data is available for this VIN. We recommend requesting physical logbook, title documents, and service records from the seller before purchase.",
    "official_registry_links": {
      "SG": "https://www.lta.gov.sg/content/ltagov/en/getting_around/driving_in_singapore/owning_a_vehicle/vehicle_information.html"
    }
  },
  "metadata": {
    "lookup_timestamp": "2026-05-17T09:45:33+07:00",
    "sources_queried": ["nhtsa_vpic", "ford_us_decoder", "licensed_history_db", "carquery_api", "one2car_th", "sgcarmart", "mudah_my"],
    "sources_successful": ["nhtsa_vpic"],
    "sources_skipped": [],
    "stop_reason": "sources_exhausted",
    "ttl_seconds": 3600,
    "market_hint_applied": "SG",
    "non_standard_vin": false,
    "seller_supplement_requested": true
  }
}
```

---

### C. MVP Acceptance Criteria Checklist

Each item is **binary: PASS / FAIL**. All MUST items must PASS before MVP public launch.

**VIN Validation**
- [ ] VIN with I, O, or Q returns 400 with field-level error message
- [ ] VIN shorter than 17 chars returns 400 with character count in message
- [ ] VIN longer than 17 chars returns 400
- [ ] US-origin VIN with wrong check digit returns 400 with explanation
- [ ] Non-US VIN with wrong check digit returns 200 with advisory warning (not blocked)
- [ ] Lowercase VIN normalizes to uppercase before processing
- [ ] VIN with leading/trailing whitespace normalizes correctly

**Async Lookup**
- [ ] Non-cached lookup returns 202 + job_id within 500 ms
- [ ] Job status endpoint returns partial identity data within 5 s (P95 over 50 test VINs)
- [ ] Job completes within 30 s for all test VINs (P99)
- [ ] Cached lookup returns 200 within 500 ms on second call with same VIN
- [ ] Job with all sources exhausted returns status=not_found with user_message

**Discovery Engine**
- [ ] Audit log records every source queried per lookup
- [ ] Engine queries at least 3 source types per lookup
- [ ] Engine does not exceed 30 s global timeout for any lookup
- [ ] Engine continues when one source times out (sources_skipped populated)
- [ ] Engine stops when rich_profile threshold met (stop_reason=rich_profile)

**Anti-Hallucination**
- [ ] Every non-null field in response has non-empty sources array
- [ ] Fields with no source data return null + data_available: false (not a guess)
- [ ] Inferred fields (no direct source) have confidence ≤ 0.50 and are labelled "inferred"
- [ ] Red-team QA: 10 obscure VINs do not return fabricated specs

**Recall Lookup**
- [ ] VINs with known NHTSA open recalls return those recalls in open_recalls array
- [ ] VINs with no recalls return recall_count: 0 and open_recalls: []
- [ ] Recall lookup does not block identity/spec delivery (runs in parallel)

**Trust & Safety**
- [ ] tamper_signal: true returned for US VINs with check digit mismatch
- [ ] Salvage title flag displayed as red badge when title_status=salvage
- [ ] Disclaimer text present on every result page

**UI / UX**
- [ ] VIN input auto-uppercases as user types
- [ ] Loading skeleton renders within 200 ms of form submit
- [ ] First partial result (identity card) renders within 5 s (observed in browser)
- [ ] Buyer Summary card renders title status, recall count, accident count prominently
- [ ] Seller Listing Helper card renders pre-filled spec fields
- [ ] Not-found state shows user-facing explanation and next-step actions
- [ ] Supplement form opens and is submittable (stores to backend)
- [ ] Source attribution expandable section present on each result card

**Compliance**
- [ ] No PII (name, plate, email) logged alongside VIN in lookup audit log
- [ ] PDPA consent banner shown to TH-market users on first visit
- [ ] Data retention automated TTL verified: result cache expires after 24 h
- [ ] Penetration test completed with no critical/high findings outstanding

**NFRs**
- [ ] Load test at 50 concurrent lookups: P99 < 30 s, zero 5xx errors
- [ ] API availability ≥ 99.5% over 30-day staging period
- [ ] Cost per lookup ≤ USD 0.50 measured over 100 test lookups

---

*End of PRD-VIN-Vehicle-Intelligence.md — Version 1.0*
