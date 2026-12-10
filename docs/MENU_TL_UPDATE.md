# 互動選單與 TL 語言切換器

## TL 語言切換器（選項 10）

選項 10 會建立 `game/unren-language.rpy`。支援範圍為 Ren'Py 7.x、8.x；Ren'Py 6.x 不支援。版本偵測採用明確的發行中繼資料，不使用 Python 執行環境資料夾名稱猜測版本。

### 版本辨識順序

1. 優先讀取遊戲發行包內的 `game/script_version.txt`。Ren'Py 打包程式在沒有自訂 `script_version.rpy`／`script_version.rpyc` 時，會將引擎 `version_tuple`（移除 commit 部分）寫入這個檔案，例如 `(7, 8, 2)` 或 `(8, 1, 3)`。
2. 若發行包沒有 `game/script_version.txt`，再讀取可取得的 `renpy/vc_version.py` 建置中繼資料。
3. 若兩種中繼資料同時存在，必須一致；格式錯誤、版本不支援或資料互相矛盾時，拒絕安裝語言切換器。
4. 不以 `lib/py2-*`、`lib/py3-*` 或 `__pycache__` 等執行環境目錄推測語言切換功能的支援版本。

`script_version.txt` 是 Ren'Py 發行包常見的引擎版本標記；`vc_version.py` 是引擎／SDK 建置資訊，不保證每個遊戲發行包都附帶。因此不可只依賴 `vc_version.py`。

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
