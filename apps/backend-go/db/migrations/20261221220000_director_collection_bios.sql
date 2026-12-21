-- +goose Up
UPDATE collection SET description = 'Японский режиссёр (1910–1998). «Рашомон», «Семь самураев» — одна из ключевых фигур мирового кино.'
WHERE slug = 'director-akira-kurosawa';

UPDATE collection SET description = 'Американский режиссёр. «Криминальное чтиво», «Бесславные ублюдки» — поп-культура, диалоги и жёсткий монтаж.'
WHERE slug = 'director-quentin-tarantino';

UPDATE collection SET description = 'Британско-американский режиссёр. «Помни», «Начало», «Тёмный рыцарь» — блокбастеры и нелинейный сюжет.'
WHERE slug = 'director-christopher-nolan';

UPDATE collection SET description = 'Южнокорейский режиссёр. «Олдбой», трилогия «Месть» — триллер, драма и узнаваемая визуальная манера.'
WHERE slug = 'director-park-chan-wook';

UPDATE collection SET description = 'Американский режиссёр. «Семь», «Бойцовский клуб», «Зодиак» — мрачный психологический триллер и точная режиссура.'
WHERE slug = 'director-david-fincher';

-- +goose Down
UPDATE collection SET description = 'Фильмография режиссёра — оценивай и закрывай.'
WHERE slug IN (
  'director-akira-kurosawa',
  'director-quentin-tarantino',
  'director-christopher-nolan',
  'director-park-chan-wook',
  'director-david-fincher'
);
