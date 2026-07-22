-- =============================================================================
-- 1. SEED DATA TABEL: petani_master
-- =============================================================================
INSERT INTO petani_master (id, nik, nama, telepon, alamat, created_at, updated_at)
VALUES 
(1, '3201020304050607', 'Ahmad Sukarno', '081234567890', 'Jl. Tani Makmur No. 12, Suka Maju', NOW(), NOW()),
(2, '5102030405060708', 'I Wayan Sudarta', '081398765432', 'Banjar dinas Subak Beluluk, Bali', NOW(), NOW()),
(3, '1203040506070809', 'Siti Aminah', '085711223344', 'Kampung Nelayan RT 02/RW 05, Belawan', NOW(), NOW())
ON CONFLICT (id) DO NOTHING;

-- Menyelaraskan kembali sequence auto-increment id setelah di-insert manual
SELECT setval(pg_get_serial_sequence('petani_master', 'id'), coalesce(max(id), 1)) FROM petani_master;


-- =============================================================================
-- 2. SEED DATA TABEL: survey_submission
-- =============================================================================
INSERT INTO survey_submission (id, petani_master_id, periode_survey, enumerator_name, status, submitted_at, created_at)
VALUES 
(101, 1, 'Mei 2026', 'Budi Kusuma', 'analyzed', NOW(), NOW() - INTERVAL '2 days'),
(102, 2, 'Mei 2026', 'Budi Kusuma', 'draft', NULL, NOW() - INTERVAL '1 days'),
(103, 3, 'Juni 2026', 'Siska Amelia', 'submitted', NOW(), NOW())
ON CONFLICT (id) DO NOTHING;

SELECT setval(pg_get_serial_sequence('survey_submission', 'id'), coalesce(max(id), 1)) FROM survey_submission;


-- =============================================================================
-- 3. SEED DATA TABEL: survey_detail (Menggunakan tipe teks/JSONB)
-- =============================================================================
INSERT INTO survey_detail (id, survey_submission_id, data_d2, data_d4, data_d6, catatan_kualitatif, updated_at)
VALUES 
(
    1, 101, 
    '{"luas_hektar": 1.5, "status_kepemilikan": "milik_sendiri", "irigasi": "teknis"}', 
    '{"komoditas_utama": "Padi Varietas Ciherang", "musim_tanam_per_tahun": 2}', 
    '{"panen_terakhir": 4500, "harga_jual_per_kg": 6500, "kendala": "pupuk_langka"}', 
    'Petani memiliki motivasi tinggi namun terkendala modal pupuk subsidi.', NOW()
),
(
    2, 102, 
    '{"luas_hektar": 0.8, "status_kepemilikan": "sewa", "irigasi": "tadah_hujan"}', 
    '{"komoditas_utama": "Jagung Hibrida", "musim_tanam_per_tahun": 1}', 
    '{"panen_terakhir": 2100, "harga_jual_per_kg": 4200, "kendala": "kekeringan"}', 
    'Lahan tadah hujan sangat berisiko tinggi saat musim kemarau panjang.', NOW()
),
(
    3, 103, 
    '{"luas_hektar": 2.0, "status_kepemilikan": "bagi_hasil", "irigasi": "semi_teknis"}', 
    '{"komoditas_utama": "Cabai Rawit Merah", "musim_tanam_per_tahun": 3}', 
    '{"panen_terakhir": 800, "harga_jual_per_kg": 25000, "kendala": "hama_patek"}', 
    'Produktivitas tinggi, fluktuasi harga pasar cabai menjadi perhatian utama.', NOW()
)
ON CONFLICT (survey_submission_id) DO UPDATE 
SET data_d2 = EXCLUDED.data_d2, data_d4 = EXCLUDED.data_d4, data_d6 = EXCLUDED.data_d6, catatan_kualitatif = EXCLUDED.catatan_kualitatif, updated_at = NOW();

SELECT setval(pg_get_serial_sequence('survey_detail', 'id'), coalesce(max(id), 1)) FROM survey_detail;


-- =============================================================================
-- 4. SEED DATA TABEL: survey_analysis_result
-- =============================================================================
INSERT INTO survey_analysis_result (id, survey_submission_id, skor_motivasi_kapasitas, skor_kondisi_ekonomi, skor_praktik_budidaya, skor_keterlibatan_lembaga, skor_akses_keuangan, skor_posisi_pasar, indeks_kesiapan_total, segmen, calculated_at)
VALUES 
(
    1, 101, 
    80.0, -- 25% (Bobot: 20.0)
    70.0, -- 20% (Bobot: 14.0)
    75.0, -- 20% (Bobot: 15.0)
    65.0, -- 15% (Bobot: 9.75)
    60.0, -- 10% (Bobot: 6.0)
    85.0, -- 10% (Bobot: 8.5)
    73.25, -- Total Indeks Akhir
    'Perintis', NOW()
)
ON CONFLICT (survey_submission_id) DO UPDATE 
SET indeks_kesiapan_total = EXCLUDED.indeks_kesiapan_total, segmen = EXCLUDED.segmen, calculated_at = NOW();

SELECT setval(pg_get_serial_sequence('survey_analysis_result', 'id'), coalesce(max(id), 1)) FROM survey_analysis_result;