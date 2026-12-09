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
10. TL 語言切換器（滑鼠移入展開／F6）
11. 將存檔位置改為 GAME/save

選項 3 不修改便利功能；選項 4 執行 1、2、6–9；選項 5 僅執行 6–9。選項 10、11 都是獨立選項，不會被 4、5 自動套用。

## TL 語言切換器

選項 10 會新增 `game/unren-language.rpy`。遊戲畫面右上角會顯示收合的「語」標籤，滑鼠移入時展開成「Language (F6)」；點擊按鈕或按 F6 都能開啟語言選單。清單只讀取 `config.gamedir/tl/` 下已存在的直接子資料夾。選取資料夾名稱後，以 Ren'Py `Language()` action 切換；`Original Text` 會切回預設語言。

這個方法不修改 `screens.rpy`、不覆寫 preferences screen，也不改動 `game_menu`。它使用獨立 overlay screen，避免依賴每款遊戲不同的偏好設定畫面結構。

語言選單只顯示 Ren'Py 公開 API `renpy.known_languages()` 已載入的語言，不修改 `renpy.game.script.translator.languages` 等內部資料。

注意：語言資料夾必須已存在且包含可用的 Ren'Py 翻譯檔案。新增切換選單不會自動建立翻譯內容。某些遊戲在特定情境會關閉 overlay，該情境下 F6 可能無法開啟。

## 便利功能修正

- 開發者模式只設定 `config.developer = True`；該模式已包含 SHIFT+O 主控台及 SHIFT+D 開發者選單，不再重複設定 `config.console`。
- F5/F9 透過獨立 overlay screen 綁定 `QuickSave()`／`QuickLoad()`，不再假設 `config.underlay[0]` 必然是 Keymap。
- 回滾設定保留遊戲原有 keymap，僅在缺少時追加 PageUp、`mousedown_4`；並在 `dismiss` 缺少時追加 `mousedown_5`。
- 不再替換 `renpy.block_rollback`，因此保留遊戲作者設定的回滾界線。
- 回滾長度和硬限制維持 256；這是擴增範圍，不是無限回滾。

## 遊戲內存檔

選項 11 會建立 `game/save/` 及 `game/unren-save-location.rpy`。RPY 在 `python early` 階段設定 `config.savedir` 為 `config.gamedir/save`（單數 `save`，不是 Ren’Py 的 `saves` 預設資料夾），將桌面平台存檔與 persistent 資料寫入遊戲內的 `save` 資料夾。Android／iOS／瀏覽器版本保留平台原本的存檔路徑。

這項功能不會自動搬移或刪除原本 `%APPDATA%\RenPy\...` 的存檔；啟用後舊存檔不會自動出現在新位置。需要舊存檔時，請先手動備份，再自行複製至 `game/save/`。遊戲目錄必須可寫入；安裝在唯讀位置可能無法存檔。此選項刻意不加入選項 4、5 的組合執行。移除 UnRen 修補檔不會刪除 `game/save/` 及其內容。
