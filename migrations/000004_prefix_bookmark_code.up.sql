-- Bookmark short codes now start with 'b-' so they can be told apart from the random codes of shortened URLs.
UPDATE bookmarks SET code = 'b-' || code WHERE LEFT(code, 2) <> 'b-';
