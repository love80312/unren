# 互動選單與 TL 語言切換器

## TL 語言切換器（選項 10）

選項 10 會建立 `game/unren-language.rpy`。支援範圍為 Ren'Py 7.x、8.x；Ren'Py 6.x 不支援。

### 版本辨識與優先順序

1. 優先讀取遊戲實際的 `game/script_version.txt`。只要檔案存在、可讀取、內容是有效的整數版本元組，且主版號為 7 或 8，就直接採用這個版本。
2. 已採用有效的 `script_version.txt` 後，不再讓其他 `vc_version.py` 或 runtime 目錄的資訊覆蓋它。`script_version.txt` 是 Ren'Py 發行程式為遊戲產生的版本標記，應以遊戲自己的標記為準。
3. 只有在 `script_version.txt` 不存在時，才讀取可取得的 `renpy/vc_version.py`。多個有效備援來源若互相矛盾，拒絕猜測；無效的候選檔會記錄原因並略過。
4. 若 `script_version.txt` 存在但格式錯誤、無法讀取或標示不支援的版本，會直接拒絕安裝，不使用其他檔案掩蓋問題。
5. 不使用 `lib/py2-*`、`lib/py3-*`、`__pycache__` 或一般 `.rpy` 語法推測語言切換器的支援版本。

選項 10 會輸出版本偵測診斷，包括實際檢查的 `game` 路徑、`script_version.txt` 是否存在、讀取／解析結果、採用來源，以及失敗原因。

### 使用方式與限制

語言選擇標籤只會在主選單顯示；點擊標籤或按 F6 開啟語言清單。開始新遊戲或載入存檔後，Ren'Py 的 `main_menu` 狀態會變成 `False`，標籤與 F6 入口便不再建立。遊戲劇情與遊戲中的暫停選單不提供語言切換；從主選單開啟的偏好設定等選單仍可使用。

這個方法不修改 `screens.rpy`、不覆寫 preferences screen，也不改動 `game_menu`。它使用獨立 overlay screen，並以 Ren'Py 原生 `Language()` action 切換，不修改 `renpy.game.script.translator.languages` 等內部資料。

語言清單只列出 `config.gamedir/tl/` 下存在、且 Ren'Py 公開 API `renpy.known_languages()` 已載入的直接子資料夾。資料夾必須包含可用的 Ren'Py 翻譯檔案；新增或修改翻譯檔案後，需要重新啟動遊戲讓 Ren'Py 載入新翻譯。若遊戲在主選單停用了 overlay screen，語言入口可能無法顯示；UnRen 不會為此強行改寫遊戲選單。

## 其他便利功能

- 開發者模式只設定 `config.developer = True`，使用 Ren'Py 內建 SHIFT+O 主控台與 SHIFT+D 開發者選單。
- F5/F9 透過獨立 overlay screen 綁定 `QuickSave()`／`QuickLoad()`，不假設 `config.underlay[0]` 是 Keymap。
- 回滾設定保留遊戲原有 keymap 與回滾限制，只在缺少時追加 PageUp、`mousedown_4`、`mousedown_5`。
- 語言切換器與單一遊戲內存檔位置都是獨立選項，不會由「全部便利功能」自動套用。

## 單一遊戲內存檔位置（選項 11）

選項 11 會建立 `game/saves/` 及 `game/unren-save-location.rpy`。桌面平台的主要存檔與 persistent 會改用 `game/saves/`。修補程式會在 Ren'Py Sync 初始化後清除 `config.extra_savedirs` 並停用 Sync，因此依賴自訂額外存檔目錄或 Ren'Py Sync 的遊戲功能也會一併停用。

既有 `%APPDATA%\RenPy\...` 存檔不會自動搬移或刪除。需要保留的 `.save` 與 `persistent` 請先備份，再手動遷移；不要用較舊的 persistent 覆蓋較新的資料。移除 `unren-save-location.rpy` 可恢復遊戲原本的存檔路徑；移除修補檔不會刪除 `game/saves/` 及其內容。
