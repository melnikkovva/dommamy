DROP TABLE IF EXISTS lms_ipr_tasks;
DROP TABLE IF EXISTS lms_ipr_stages;
DROP TABLE IF EXISTS lms_ipr_plans;

CREATE TABLE IF NOT EXISTS ipr_block (
    id INT AUTO_INCREMENT PRIMARY KEY,
    mother_id INT NOT NULL,
    title VARCHAR(200) NOT NULL,
    goal TEXT NOT NULL,
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    INDEX idx_ipr_block_mother (mother_id, created_at),
    FOREIGN KEY (mother_id) REFERENCES mother(id) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE IF NOT EXISTS ipr_task (
    id INT AUTO_INCREMENT PRIMARY KEY,
    block_id INT NOT NULL,
    title VARCHAR(300) NOT NULL,
    due_date DATE NULL,
    completed BOOLEAN NOT NULL DEFAULT FALSE,
    completed_at DATETIME NULL,
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    INDEX idx_ipr_task_block_due (block_id, due_date),
    FOREIGN KEY (block_id) REFERENCES ipr_block(id) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE IF NOT EXISTS ipr_note (
    id INT AUTO_INCREMENT PRIMARY KEY,
    mother_id INT NOT NULL,
    block_id INT NULL,
    author_id INT NOT NULL,
    text TEXT NOT NULL,
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    INDEX idx_ipr_note_mother_created (mother_id, created_at),
    FOREIGN KEY (mother_id) REFERENCES mother(id) ON DELETE CASCADE,
    FOREIGN KEY (block_id) REFERENCES ipr_block(id) ON DELETE CASCADE,
    FOREIGN KEY (author_id) REFERENCES app_user(id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;