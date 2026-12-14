-- v22 (compatible with v18+): Store the emoji of custom emoji tapbacks

ALTER TABLE tapback ADD COLUMN emoji TEXT NOT NULL DEFAULT '';
