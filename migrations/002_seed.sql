INSERT INTO plans (code, name, max_lpse, allow_filter_jenis_pengadaan)
VALUES
('free', 'FREE', 1, 0),
('starter', 'STARTER', 5, 1)
ON DUPLICATE KEY UPDATE
name=VALUES(name),
max_lpse=VALUES(max_lpse),
allow_filter_jenis_pengadaan=VALUES(allow_filter_jenis_pengadaan);

INSERT INTO lpse_sources (name, base_url, daerah, active)
VALUES
('LPSE Kota Bandung', NULL, 'Bandung', 1),
('LPSE Kota Malang', NULL, 'Malang', 1)
ON DUPLICATE KEY UPDATE active=VALUES(active);
