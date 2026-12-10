ALTER TABLE event
    ADD COLUMN ends_at TIMESTAMP NULL AFTER starts_at;

UPDATE event
SET ends_at = DATE_ADD(starts_at, INTERVAL 2 HOUR)
WHERE ends_at IS NULL;

ALTER TABLE event
    MODIFY COLUMN ends_at TIMESTAMP NOT NULL;

ALTER TABLE participation
    ADD COLUMN call_status VARCHAR(20) NOT NULL DEFAULT 'not_called' AFTER mother_id,
    ADD COLUMN attendance_status VARCHAR(20) NOT NULL DEFAULT 'pending' AFTER call_status,
    ADD COLUMN call_note VARCHAR(500) NOT NULL DEFAULT '' AFTER attendance_status;

UPDATE participation
SET call_status = 'not_recorded',
    attendance_status = CASE status
        WHEN 'came' THEN 'came'
        WHEN 'absent' THEN 'absent'
        ELSE 'pending'
    END;