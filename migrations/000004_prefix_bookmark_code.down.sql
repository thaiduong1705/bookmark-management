UPDATE bookmarks SET code = SUBSTRING(code FROM 3) WHERE LEFT(code, 2) = 'b-';
