-- =============================================================================
-- 1. MEMBUAT TABEL: petani_master
-- =============================================================================
CREATE TABLE IF NOT EXISTS petani_master (
    id SERIAL PRIMARY KEY,
    nik VARCHAR(16) UNIQUE NOT NULL,
    nama VARCHAR(255) NOT NULL,
    telepon VARCHAR(20),
    alamat TEXT,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

-- Index untuk mempercepat pencarian integrasi berdasarkan NIK
CREATE INDEX IF NOT EXISTS idx_petani_nik ON petani_master(nik);


-- =============================================================================
-- 2. MEMBUAT TABEL: survey_submission
-- =============================================================================
CREATE TABLE IF NOT EXISTS survey_submission (
    id SERIAL PRIMARY KEY,
    petani_master_id INT NOT NULL,
    periode_survey VARCHAR(50) NOT NULL,
    enumerator_name VARCHAR(255) NOT NULL,
    status VARCHAR(50) DEFAULT 'draft', -- draft, submitted, analyzed
    submitted_at TIMESTAMP WITH TIME ZONE,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    
    CONSTRAINT fk_submission_petani 
        FOREIGN KEY (petani_master_id) 
        REFERENCES petani_master(id) 
        ON DELETE CASCADE
);


-- =============================================================================
-- 3. MEMBUAT TABEL: survey_detail
-- =============================================================================
CREATE TABLE IF NOT EXISTS survey_detail (
    id SERIAL PRIMARY KEY,
    survey_submission_id INT UNIQUE NOT NULL, -- UNIQUE memastikan 1 submission hanya punya 1 detail (1-to-1)
    data_d2 JSONB NOT NULL DEFAULT '{}'::jsonb,
    data_d4 JSONB NOT NULL DEFAULT '{}'::jsonb,
    data_d6 JSONB NOT NULL DEFAULT '{}'::jsonb,
    catatan_kualitatif TEXT,
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    
    CONSTRAINT fk_detail_submission 
        FOREIGN KEY (survey_submission_id) 
        REFERENCES survey_submission(id) 
        ON DELETE CASCADE
);


-- =============================================================================
-- 4. MEMBUAT TABEL: survey_analysis_result
-- =============================================================================
CREATE TABLE IF NOT EXISTS survey_analysis_result (
    id SERIAL PRIMARY KEY,
    survey_submission_id INT UNIQUE NOT NULL, -- 1-to-1 dengan sesi submission
    skor_motivasi_kapasitas NUMERIC(5, 2) DEFAULT 0.00,
    skor_kondisi_ekonomi NUMERIC(5, 2) DEFAULT 0.00,
    skor_praktik_budidaya NUMERIC(5, 2) DEFAULT 0.00,
    skor_keterlibatan_lembaga NUMERIC(5, 2) DEFAULT 0.00,
    skor_akses_keuangan NUMERIC(5, 2) DEFAULT 0.00,
    skor_posisi_pasar NUMERIC(5, 2) DEFAULT 0.00,
    indeks_kesiapan_total NUMERIC(5, 2) DEFAULT 0.00,
    segmen VARCHAR(100), -- Penggerak, Perintis, Pemerhati, Pemula
    calculated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    
    CONSTRAINT fk_analysis_submission 
        FOREIGN KEY (survey_submission_id) 
        REFERENCES survey_submission(id) 
        ON DELETE CASCADE
);