# 互動選單與 TL 語言切換器

## 互動選單

1. 解包 RPA
2. 反編譯 RPYC／RPYMC
3. 解包 RPA + 反編譯 RPYC／RPYMC（1+2）
4. 通通做（1、2、6–9）
5. 全部便利功能（6–9）
6. 開發者模式（SHIFT+O／SHIFT+D）
7. 快速存檔／讀檔（F5／F9）
8. 略過未讀內容
9. 回滾與滾輪操作
10. TL 語言切換器（僅主選單；Ren'Py 7.x／8.x）
11. 單一存檔位置（GAME/saves）

選項 3 不修改便利功能；選項 4 執行 1、2、6–9；選項 5 僅執行 6–9。選項 10、11 都是獨立選項，不會被 4、5 自動套用。

## TL 語言切換器

選項 10 要求遊戲提供 `renpy/vc_version.py` 版本中繼資料，且內容必須明確指出 Ren'Py 7.x 或 8.x。只靠 Python runtime 資料夾推測版本不算通過。Ren'Py 6.x 不支援；如果中繼資料缺少、不支援或互相矛盾，UnRen 會拒絕安裝此功能，不會猜測版本。

選項 10 會新增 `game/unren-language.rpy`。語言選擇標籤只會在 Ren'Py 主選單情境顯示，點擊標籤或按 F6 開啟語言清單。開始新遊戲或載入存檔後，Ren'Py 的 `main_menu` 狀態會變成 `False`，標籤與 F6 快捷鍵便不會建立；遊戲劇情及遊戲中的暫停選單不提供語言切換。從主選單開啟的偏好設定等選單仍屬主選單情境，因此仍可切換。

這個方法使用 Ren'Py 7／8 內建的 `main_menu` 狀態作為主選單判斷，並在無法取得該狀態時採取隱藏處理。它不修改 `screens.rpy`、不覆寫 preferences screen，也不改動 `game_menu`。它使用獨立 overlay screen，避免依賴每款遊戲不同的偏好設定畫面結構。

語言清單只讀取 `config.gamedir/tl/` 下已存在的直接子資料夾，並且只列出 Ren'Py 公開 API `renpy.known_languages()` 已載入的語言。選取資料夾名稱後，以 Ren'Py 原生 `Language()` action 切換；`Original Text` 會切回預設語言。不修改 `renpy.game.script.translator.languages` 等內部資料。

注意：語言資料夾必須已存在且包含可用的 Ren'Py 翻譯檔案。新增切換選單不會自動建立翻譯內容。新增或修改翻譯檔案後，仍須重新啟動遊戲讓 Ren'Py 載入新翻譯。某些遊戲可能在主選單情境停用 overlay screen；遇到這種情況時，標籤與 F6 入口可能無法顯示，UnRen 不會改寫遊戲選單來強行插入按鈕。

## 便利功能修正

- 開發者模式只設定 `config.developer = True`；該模式已包含 SHIFT+O 主控台及 SHIFT+D 開發者選單，不再重複設定 `config.console`。
- F5/F9 透過獨立 overlay screen 綁定 `QuickSave()`／`QuickLoad()`，不再假設 `config.underlay[0]` 必然是 Keymap。
- 回滾設定保留遊戲原有 keymap，僅在缺少時追加 PageUp、`mousedown_4`；並在 `dismiss` 缺少時追加 `mousedown_5`。
- 不再替換 `renpy.block_rollback`，因此保留遊戲作者設定的回滾界線。
- 回滾長度和硬限制維持 256；這是擴增範圍，不是無限回滾。

## 單一遊戲內存檔位置

選項 11 會建立 `game/saves/` 及 `game/unren-save-location.rpy`。在 Windows 等桌面平台，RPY 會在 `python early` 階段將 `config.savedir` 指向 `config.gamedir/saves`，與 Ren'Py 7.8.2 內建的遊戲資料夾存檔位置完全相同。Ren'Py 的 `MultiLocation` 會把相同路徑去重，因此不會再另外使用 AppData 主存檔目錄。

Ren'Py 7.8.2 的 `00sync.rpy` 會在 `init 1100` 將 `config.savedir/sync` 加入 `config.extra_savedirs`。UnRen 的修補檔在 `init 1101` 清空 `config.extra_savedirs` 並停用 `config.has_sync`，避免 Sync 重新加入第二個存檔位置。Android、iOS、macOS app bundle、瀏覽器版本保留平台原本的存檔管理方式。

啟用後只使用 `game/saves/`。既有 `%APPDATA%\RenPy\...` 存檔不會自動搬移或刪除；需要保留的 `.save` 與 `persistent` 請先備份，再手動複製到 `game/saves/`，並確認不要用較舊的 persistent 覆蓋較新的資料。舊版選項 11 建立的單數 `game/save/` 資料夾會保留，不會自動刪除或搬移；此修正版不再使用它。

這項功能會清空所有 `config.extra_savedirs`，不只停用 Ren'Py Sync；依賴自訂額外存檔目錄或 Sync 的遊戲功能也會一併停用。遊戲安裝目錄必須可寫入。移除 `unren-save-location.rpy` 可恢復遊戲原本的存檔路徑設定；移除 UnRen 修補檔不會刪除 `game/saves/` 及其內容。
