# PoE2 Client Data: Clipboard & `Client.txt`

Два единственных легальных и безопасных источника игровых данных в рантайме (без чтения памяти!).

## 1. Буфер обмена (Clipboard Item Text)

Когда игрок наводит курсор на предмет в PoE2 и нажимает:
- **`Ctrl+C`** — копируется базовый текст предмета.
- **`Ctrl+Alt+C`** — копируется **расширенное описание** (с тирами модов `T1`/`T2`, типом `Prefix`/`Suffix`, диапазонами роллов, источником мода — Essence / Desecrated / Corrupted / Rune и т.д.).

### Пример структуры (разделитель секций — `--------`)
```text
Item Class: Rings
Rarity: Rare
Gale Grasp
Gold Ring
--------
Requirements:
Level: 54
--------
Item Level: 72
--------
Sockets: S
--------
+15 to Intelligence
+32 to maximum Mana
+28% to Fire Resistance
+35% to Cold Resistance
+12% to Lightning Resistance
Regenerate 4.2 Life per second
--------
Flavour Text:
...
```

### Что обязательно должен учитывать парсер PoE2 (`internal/poe2/parser`)
- Переводы строк `\r\n` (Windows) и `\n` — нормализовать в начале!
- **PoE2-специфичные классы и сущности:**
  - `Waystones` (tier, delirium, corruption, modifiers)
  - `Tablets` (Precursor / Breach / Delirium / Ritual / Expedition)
  - `Runes`, `Soul Cores`, `Charms`
  - `Uncut Skill Gems` / `Uncut Spirit Gems` / `Uncut Support Gems` (уровень гема!)
  - `Spirit` на броне/скипетрах/амулетах
  - `Quality`, `Item Level`, `Corrupted`, `Unidentified`, `Mirrored`, `Sanctified` / `Desecrated`
  - `Sockets: S` (не цветовые линки PoE1!) и вставленные руны/ядра (отдельный блок/пометка `(rune)` / `(augmented)` / `(enchant)` / `(implicit)`).
- **Устойчивость к патчам:** секции парсить **семантически** (по ключевым заголовкам `Item Class:`, `Rarity:`, `Requirements:`, `Item Level:`, `Sockets:`, маркерам `(implicit)`, `(enchant)`, `(rune)`), а **не** по жёсткому индексу блока `sections[3]`!
- **Нормализация чисел для матчинга модов:**
  - `+35% to Cold Resistance` → шаблон `+#% to Cold Resistance` + `value=35`.
  - Учитывать диапазонные моды (`Adds 12 to 24 Physical Damage` → среднее `(min+max)/2`), float значения (`Regenerate 4.2 Life per second`), множественные значения.
- **Золотые фикстуры (`testdata/`):** на старте Phase 1 собрать минимум 25–40 реальных дампов `Ctrl+C` и `Ctrl+Alt+C` разных редкостей и классов из текущего патча PoE2, покрыть table-driven тестами и fuzz-тестом (`go test -fuzz`).

> Референс по формату и краям PoE2: открытый проект [Exiled Exchange 2](https://github.com/Kvan7/Exiled-Exchange-2) (подход к парсингу и маппингу модов — полезно сверять после крупных патчей GGG).

## 2. Лог клиента (`Client.txt`)

### Типичные пути установки на Windows
- **Steam:** `C:\Program Files (x86)\Steam\steamapps\common\Path of Exile 2\logs\Client.txt` (плюс проверка дополнительных Steam-библиотек через `libraryfolders.vdf`!).
- **Standalone:** `C:\Program Files (x86)\Grinding Gear Games\Path of Exile 2\logs\Client.txt`.
- **Epic Games / кастомный диск:** ручной выбор файла в настройках + автодетект по запущенному окну PoE2 (через путь процесса).

### Формат строки
```text
YYYY/MM/DD HH:MM:SS [MS] [INFO Client [PID]] <Message>
```

### События, которые отслеживаем
1. **Смена зоны:**
   ```text
   2026/01/15 12:04:11 12345678 [INFO Client 1234] : You have entered The Clearfell Encampment.
   ```
2. **Входящие / исходящие шёпоты и торговые сообщения:**
   ```text
   2026/06/04 15:12:40 99112233 [INFO Client 1234] @From PlayerName: Hi, I would like to buy your ...
   ```
   > **Известная особенность PoE2 (quirk):** в ранних патчах EA GGG временно меняла формат `@From` / `@To` в `Client.txt`. Парсер должен строиться на **конфигурируемом/версионируемом наборе шаблонов** (поддерживать оба варианта, с и без `@From`/`@To`, плюс ловить смену локали клиента: EN/RU и т.д. через словарь префиксов).
3. **Уведомления async/merchant сделок** — точный формат зафиксировать в `testdata/` сразу после сбора свежих логов текущего патча.

### Требования к `logtail` на Windows
- Открывать файл с флагами **share read/write/delete** (`FILE_SHARE_READ | FILE_SHARE_WRITE | FILE_SHARE_DELETE`), иначе можно помешать записи/ротации самой игре! (Надёжнее написать ~100 строк собственного tailer на `golang.org/x/sys/windows` или проверить совместимость выбранной либы на Windows!)
- На старте делать `Seek(0, io.SeekEnd)` — **не перечитывать** многогигабайтный старый лог!
- Учитывать **усечение / ротацию** (`stat.Size() < offset` → сбросить offset на `0`).
- Декодировать UTF-8 (PoE2 пишет UTF-8, но корректно переживать неполные хвостовые строки до `\n`).
- Предфильтровать строки быстрым `bytes.Contains` **до** запуска regex.
- **Важно:** `Client.txt` НИКОГДА не содержит статы предметов — для price check используется только буфер обмена.
