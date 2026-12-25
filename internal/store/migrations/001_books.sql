CREATE TABLE books (
    id     INTEGER PRIMARY KEY AUTOINCREMENT,
    title  TEXT NOT NULL,
    author TEXT NOT NULL,
    isbn   TEXT NOT NULL, -- 10 or 13 characters without hyphens, or empty
    status TEXT NOT NULL CHECK (status IN ('want', 'reading', 'read')),
    notes  TEXT NOT NULL,
    cover  TEXT NOT NULL -- key of a color in internal/views/covers.go
);
