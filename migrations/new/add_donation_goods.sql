ALTER TABLE donation
    ADD COLUMN donation_type VARCHAR(20) NOT NULL DEFAULT 'money' AFTER donor_id,
    ADD COLUMN item_description VARCHAR(500) NOT NULL DEFAULT '' AFTER amount,
    ADD COLUMN quantity INT NOT NULL DEFAULT 0 AFTER item_description;