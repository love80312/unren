# 互動選單與 TL 語言切換器

## TL 語言切換器（選項 10）

選項 10 會建立 `game/unren-language.rpy`。支援範圍為 Ren'Py 7.x、8.x；Ren'Py 6.x 不支援。

### 顯示方式與主選單限制

語言切換器使用獨立 screen，不修改遊戲的 `screens.rpy`、`navigation`、preferences screen 或 `game_menu`。

- Ren'Py 7.5.3 以上及 Ren'Py 8.0.3 以上，優先加入 `config.always_shown_screens`。官方定義這類 screen 即使在主選單、遊戲選單或介面隱藏時也會顯示，因此不會因遊戲停用 overlay 而消失。
- 較舊的 Ren'Py 7.x／8.x 若沒有 `config.always_shown_screens`，會退回 `config.overlay_screens`，並在 `log.txt` 留下相容性訊息。這類舊版遊戲若自行隱藏 overlay，仍可能無法在主選單顯示；若要把按鈕直接插入遊戲的 navigation 清單，必須另行修改遊戲選單 screen，不能用通用 overlay 保證所有遊戲版型都正確。
- Screen 本身使用較高的 `zorder`，避免被主選單的普通 screen 遮住。
- 按鈕與 F6 都放在 `main_menu` 條件內。進入新遊戲或載入存檔後不顯示、不接受 F6；主選單開啟的偏好設定仍屬主選單情境。

這次不將語言按鈕硬塞進 `navigation` 或 `preferences`，避免重寫遊戲既有選單、按鈕順序、樣式與 GUI 變數。要直接成為主選單原生按鈕，必須依照每款遊戲的 `screens.rpy` 版型做個別整合。

### 語言清單

語言清單只列出 `config.gamedir/tl/` 下存在、且 Ren'Py 公開 API `renpy.known_languages()` 已載入的直接子資料夾。資料夾必須包含可用的 Ren'Py 翻譯檔案；新增或修改翻譯檔案後，需要重新啟動遊戲讓 Ren'Py 載入新翻譯。

切換使用 Ren'Py 原生 `Language()` action，不修改 `renpy.game.script.translator.languages` 等內部資料。`Original Text` 會呼叫 `Language(None)`。

### 版本辨識

1. 優先讀取遊戲實際的 `game/script_version.txt`。有效且主版號為 7 或 8 時直接採用。
2. `script_version.txt` 有效時，不讓其他 `vc_version.py` 或 runtime 目錄覆蓋。
3. 只有 `script_version.txt` 不存在時，才讀取 `renpy/vc_version.py`；多個有效備援來源矛盾時拒絕猜測。
4. 檔案存在但格式錯誤、無法讀取或版本不支援時，拒絕安裝，不以其他資料掩蓋。

## 其他便利功能

- 開發者模式只設定 `config.developer = True`，使用 Ren'Py 內建 SHIFT+O 主控台與 SHIFT+D 開發者選單。
- F5/F9 透過獨立 overlay screen 綁定 `QuickSave()`／`QuickLoad()`，不假設 `config.underlay[0]` 是 Keymap。
- 回滾設定保留遊戲原有 keymap 與回滾限制，只在缺少時追加 PageUp、`mousedown_4`、`mousedown_5`。
- 語言切換器與單一遊戲內存檔位置都是獨立選項，不會由「全部便利功能」自動套用。

## 單一遊戲內存檔位置（選項 11）

選項 11 會建立 `game/saves/` 及 `game/unren-save-location.rpy`。桌面平台的主要存檔與 persistent 會改用 `game/saves/`。修補程式會在 Ren'Py Sync 初始化後清除 `config.extra_savedirs` 並停用 Sync，因此依賴自訂額外存檔目錄或 Ren'Py Sync 的遊戲功能也會一併停用。

既有 `%APPDATA%\\RenPy\\...` 存檔不會自動搬移或刪除。需要保留的 `.save` 與 `persistent` 請先備份，再手動遷移；不要用較舊的 persistent 覆蓋較新的資料。移除 `unren-save-location.rpy` 可恢復遊戲原本的存檔路徑；移除修補檔不會刪除 `game/saves/` 及其內容。
