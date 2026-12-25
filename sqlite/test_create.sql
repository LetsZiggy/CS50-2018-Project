CREATE TABLE IF NOT EXISTS test_table (
	id INTEGER NOT NULL,
	sentence TEXT NOT NULL,
	archived INTEGER NOT NULL DEFAULT FALSE,

	PRIMARY KEY (id),
	CHECK (archived IN (0, 1))
);

INSERT INTO
	test_table (sentence, archived)
VALUES
	('Test Row 1', TRUE),
	('Test Row 2', FALSE),
	('Test Row 3', TRUE);
