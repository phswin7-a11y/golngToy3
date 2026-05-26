-- 사용자 테이블
CREATE TABLE IF NOT EXISTS t_user (
    user_idx INT AUTO_INCREMENT PRIMARY KEY COMMENT '사용자 고유 IDX',
    user_id VARCHAR(50) UNIQUE NOT NULL COMMENT '사용자 ID (중복 불가)',
    username VARCHAR(50) NOT NULL COMMENT '사용자 이름(닉네임)',
    email VARCHAR(100) NOT NULL COMMENT '이메일',
    password VARCHAR(255) NOT NULL COMMENT '비밀번호 (암호화 저장)',
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP COMMENT '생성일시',
    last_login DATETIME NULL COMMENT '마지막 로그인',
    INDEX idx_user_id (user_id),
    INDEX idx_email (email)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

-- 게시판 글 테이블
CREATE TABLE IF NOT EXISTS t_board (
    board_id INT AUTO_INCREMENT PRIMARY KEY COMMENT '게시글 고유 ID',
    user_idx INT NOT NULL COMMENT '작성자 IDX',
    title VARCHAR(200) NOT NULL COMMENT '글 제목',
    content TEXT NOT NULL COMMENT '글 내용',
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP COMMENT '작성일시',
    updated_at DATETIME DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '수정일시',
    FOREIGN KEY (user_idx) REFERENCES t_user(user_idx) ON DELETE CASCADE,
    INDEX idx_user_idx (user_idx),
    INDEX idx_created_at (created_at)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

-- 댓글 테이블
CREATE TABLE IF NOT EXISTS t_comment (
    comment_id INT AUTO_INCREMENT PRIMARY KEY COMMENT '댓글 고유 ID',
    board_id INT NOT NULL COMMENT '게시글 ID',
    user_idx INT NOT NULL COMMENT '작성자 IDX',
    content TEXT NOT NULL COMMENT '댓글 내용',
    made_at DATETIME DEFAULT CURRENT_TIMESTAMP COMMENT '작성일시',
    updated_at DATETIME DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '수정일시',
    step INT DEFAULT 0 COMMENT '댓글 단계 (0=원댓글, 1=대댓글, 2=대대댓글…)',
    FOREIGN KEY (board_id) REFERENCES t_board(board_id) ON DELETE CASCADE,
    FOREIGN KEY (user_idx) REFERENCES t_user(user_idx) ON DELETE CASCADE,
    INDEX idx_board_id (board_id),
    INDEX idx_user_idx (user_idx),
    INDEX idx_made_at (made_at)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;
