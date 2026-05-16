-- Seed a few locations so /stock/receive has somewhere to land out of the box.
INSERT INTO locations (id, code, zone, type) VALUES
    ('11111111-1111-1111-1111-111111111111', 'A-01', 'A', 'rack'),
    ('22222222-2222-2222-2222-222222222222', 'A-02', 'A', 'rack'),
    ('33333333-3333-3333-3333-333333333333', 'B-01', 'B', 'bulk')
ON CONFLICT (code) DO NOTHING;
