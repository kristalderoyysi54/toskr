# 手动验收清单

本文件是原生版（`native/`）发版前的人工核对清单，分两部分：

- **实机清单**：依赖全局键盘事件（CGEventTap）、真实窗口层与焦点、系统权限（TCC）、与其他应用共用的剪贴板、多屏 / 全屏 Space、伴随停靠几何、更新安装。无头测试（`a.panel == nil`）测不到这一层，必须在签名包上实际操作。
- **已由自动化覆盖**：逻辑已有 Go 测试断言，发布前 `cd native && go test ./...` 全绿即可，不再逐条手点。

何时跑：每次正式发版（`release-native.sh` 建好草稿后、点发布前）走一遍实机清单；迭代期改到触发、投递、面板显隐 / 贴边 / 伴随、权限、截图遮罩时，只抽相关条目。

准备：

- 迭代期包「Toskr Native」默认**双击 ⌥** 触发，正式版「Toskr」默认**双击 ⇧**（`internal/store/store.go` 的 `DefaultSettings`）。下文统一写「双击触发键」。
- 发送目标用一次性 TextEdit 文档，不要发到真实对话。
- 默认开着「保持面板展开」（`TOSKR_PIN=0` 可关）；测贴边、失焦收起前先取消保持展开。
- 结果对照诊断日志：迭代期 `~/Library/Application Support/com.toskr.native/toskr-diag.log`，正式版在 `com.toskr.app/` 下。

## 实机清单

1. 任意应用无选中时双击触发键 → 面板在光标所在屏滑出，再双击收起；诊断日志有「键盘事件流已到达」。设置 → 捕获 → 划词捕获 改触发键后，旧键失效、新键生效
2. 在 TextEdit / Safari 选中文字双击触发键 → 面板不弹、HUD 气泡、卡片入库，⌘V 仍是捕获前的剪贴板内容；连续捕获显示 ×N，重复内容提示已存在、不重复入库
3. 在复制较慢的应用（Electron 聊天应用等）划词捕获，目标应用的复制晚于 350ms、早于约 1.2s 到达（从按 ⌘C 起算）→ 用户原剪贴板不被覆盖，迟到的内容不进「剪贴」页
4. 在 TextEdit 复制带粗体与链接的富文本、在 Finder 复制两个文件，各做一次发送 → 焦点回目标、粘贴成功，约 1.5s 后原剪贴板还原，再粘贴时样式 / 两个文件都在；HUD 上的应用名与实际目标一致，卡片这时才标已发送
5. 发送后 1.5s 内自己复制一段新文字 → 剪贴板保留新文字、不还原，info 气泡「发送期间你复制了新内容，原剪贴板没有还原」
6. 发送前退出目标应用、或粘贴途中用 ⌘Tab 抢走焦点 → 不粘贴（或停在已粘部分）、不按回车、卡片不标完成；面板自动唤回，目标与选中不变，warn 气泡写明原因
7. 发送方案「粘贴后」三档各发一次到 TextEdit：「从不按回车」只粘贴；「每次发送前确认」与「自动按回车 · 高风险」都先进预检（分别写「点击发送即确认，粘贴后按回车」/「本次会按回车」），点发送后粘贴并回车；预检里保留了高风险原文时改为「本次不按回车」，实际也不回车。iTerm / 终端作目标时默认命中「终端（安全）」，只粘贴不回车
8. 保持展开时从应用 A 切到应用 B 再回面板发送 → 只落到 B，目标条显示 B 的图标、名称和「可发送」。退出 B → 目标条红点「目标应用已失效」，名称后是 ↻，点名称那一段重新识别；点可用目标的名称展开发送详情，底部有「最近发送记录」
9. 从详情窗发送 / 「同时发到…」时命中预检 → 主面板弹出确认条并取得焦点；「同时发到…」菜单向窗外展开时，选中的目标照样生效
10. 预检开着时在详情窗改该卡正文 → 点发送后不粘贴，warn「预检期间卡片被改过，未发送，请重新发送」，卡片不标已发送
11. iTerm / 终端 / VS Code 在前台时唤出面板 → 磁吸其右缘、同高，拖动和缩放目标窗口时实时跟随；终端半屏靠右时面板收在屏内；切到 Safari 回到屏幕右缘；目标没有可用窗口或退出时解除磁吸、可自由拖动
12. 取消保持展开，把面板拖到屏幕外侧边缘松手 → 入坞，鼠标移开滑出、碰屏缘唤回；快捷键 / 双击唤出且没拖动时切走应用不收起；Esc 时已入坞面板沿屏缘滑出并把焦点还给原应用；右键子菜单小窗或预检打开期间，光标移出面板不滑出
13. 全屏 Safari / 终端上双击触发键 → 面板与气泡都可见；多屏时在光标所在屏弹出，屏幕接缝处不误入坞
14. HUD 气泡悬停出「撤销」，点击恢复；鼠标移开后气泡不挡下面应用的点击。开隐身模式后捕获只入库不出气泡，发送失败的 warn 仍显示
15. 自定义数据目录放在外置盘 → 退出应用 → 拔盘 → 启动：面板顶部琥珀色横幅「数据只读：自定义数据目录没接上」，启动时有 warn 气泡；改动提示「数据只读，修改未保存」，新复制不进剪贴页（剪贴记录暂停）；点「改用默认目录」→ HUD「已改用默认目录，可以正常保存」，恢复可写；接回外置盘后点「接上后重试」→ 应用重启并读回外置盘数据
16. 设置 → 数据与备份 → 数据目录「更改…」选一个空文件夹 →「迁移并重启」，重启后笔记、图片完整，数据目录行显示新路径；再选回有数据的旧目录 →「加载并重启」，内容是旧目录的那份
17. 系统设置里撤掉辅助功能后启动 → 面板顶部琥珀色横幅「需要「辅助功能」权限」；输入监控没生效时为红色「键盘事件被系统拦截」+「重置授权」。设置 → 权限 列出各项，点「授权」弹系统框或打开对应隐私面板，两项以上未授权时有「全部授权」；运行中在系统设置允许后提示重启 Toskr 生效。同一证书重新打包后授权不丢，双击捕获照常
18. Finder 选中 1 张、3 张图片分别 ⌘C → 剪贴页收进同样数量的图片卡；首次从「桌面」/「文稿」导入图片时系统弹目录授权，拒绝后出 warn 气泡、应用不崩溃
19. 按截图快捷键（默认 ⌃⌥A）：未授权屏幕录制时弹系统授权请求，并出 warn 气泡「需要「屏幕录制」权限…」、不进遮罩；授权后光标所在屏先出遮罩、其余屏随后补上，遮罩盖住菜单栏与 Dock，全屏 Space 上同样出现；悬停高亮窗口、拖框选区，Esc 逐级退出后焦点回到截图前的应用；✓ 后 ⌘V 贴出带标注的图，「剪贴」页出现图片卡；在遮罩里用中文输入法打字时候选窗显示在遮罩上方
20. 在 Safari 长网页框选后点「长截屏」上下滚动 → 长图连续、无重复段，吸顶栏只出现一次，蓝色边框和预览面板不进图；钉图置顶可拖动、滚轮缩放，右键「另存为图片…」的保存面板停留不闪退
21. 长截屏出图后在标注窗里（图比窗口高）画矩形、拖动已有图形、拖裁剪框，把指针移到窗口上缘 / 下缘附近 → 视图持续滚动、越靠边越快，终点跟着走；拖动中用滚轮 / 触控板滚动、或缩小到 100% 以下再拖，终点同样跟随；按住 ⇧ 画直线并贴边滚动，线保持约束角度；拖动中按 Esc → 放弃这一下（新画的消失，已有图形与裁剪框回到按下前），再按 Esc 才关窗
22. 截图遮罩与标注窗里的「文字」和「批注」说明：⏎ 换行，⌘⏎ / Esc / 点别处完成，批注卡右侧「⌘⏎」也能点；中文输入法有候选时按 ⏎ 只上屏、不换行不完成；多行批注出图后卡片备注逐条编号、续行缩进
23. 设置 → 更多功能 → 日历与提醒事项 打开两项 → 系统授权框；在「日历」App 新建今天的日程，约 1 秒内出现在「今天」；Toskr 新建任务几秒内出现在提醒事项「Toskr」列表，在 iPhone 上勾完成后 Toskr 标完成并弹提示
24. 应用已在运行时再次打开 .app → 不开第二个实例，面板被唤出
25. 用一份数据目录副本做：改坏 `toskr-data.json` 任一字节、或在钥匙串授权框点「拒绝」后启动 → 弹「Toskr（迭代期为 Toskr Native）无法启动」对话框写明原因并退出；数据文件逐字节不变，没有被清空或重建为空库
26. 融合进出：点主面板目标行右侧的融合图标，选 2～3 个窗口（如 Claude、Codex、终端）→ 外框出现后先显示窗口总览，点一张卡放大；右栏点图标切换，长按 ⌘ 出序号、按数字切换；拖动外框里的窗口整组一起走；「退出融合」后各窗口回到进入前的位置和大小。进入 / 加入时每个窗口有一块带应用图标的色块从原位飞进外框，退出时从外框飞回原位（约 0.3 秒，多个依次错开；系统「减弱动态效果」打开时没有）；左栏点另一个图标，舞台在约 0.2 秒内换好（日志「融合: 换窗口到位 Nms」）；焦点模式下点侧栏缩略图，缩略图先长到舞台大小再换。升级后第一次打开面板，目标行下方有一次「新功能：融合」卡，点「知道了」后不再出现
27. 融合成员暂时离开：按 Alma 的显示 / 隐藏快捷键、点某个成员的黄色按钮最小化、把一个成员挪到别的桌面 → 都留在融合里，右栏标「已隐藏」/「其他桌面」，外框不缺位；点右栏图标或再按快捷键能切回原位；诊断日志里没有「分离（窗口被隐藏或最小化）」「窗口已放回原位」。退出一个成员应用后退出融合，再点融合图标 → 它被自动启动并回到原来的位置
28. 默认组合：融合中 ∨ →「存为默认组合」→ 退出融合 → 点融合图标打开的是默认组合（成功时不弹气泡，有窗口打不开才出 warn 气泡）；不在融合时 ∨ →「清除默认组合」，再点融合图标回到上次融合
29. 融合中用快捷键 / 双击触发键叫出主面板，点外框外别处 → 面板收回（日志依次有「开关面板快捷键」「面板失焦」「侧脊收回」）；融合中 ≡ 菜单和 ⌘K 里没有「保持面板展开」，⌘P 不起作用；融合中切到推推（不在融合里）→ 右栏仍在外框旁，「完整」右上角是推推的小图标，悬停展开，目标行是推推，发一条卡片 → 推推收到，日志「check=verified」，没有「粘贴前键盘在 Toskr 的…上」之后仍在 Toskr 的记录
30. 融合中锁屏，后台 `pkill -x Toskr` 后解锁再打开 → 日志有「锁屏退出，保留 N 个窗口的归位记录」「等待解锁后归位」，各窗口回到进入融合前的位置
31. 区域提醒：在融合窗口里框选一块区域，匹配条件写一段会出现的文字，动作选「粘贴笔记」到一次性 TextEdit 文档，先试跑再启用；让区域出现匹配文字 → 只执行一次、不重复粘贴；配了 Bark 时手机收到通知，试跑不发 Bark。「AI 生成」用一句话生成整条规则，预览后要手动启用才生效
32. 台前调度开着（控制中心 → 台前调度）：融合 2～3 个窗口 → 点左侧条里融合外的应用 → 融合里的窗口被收到左侧，外框不跳、不变大小，右栏标「在台前调度」，日志有「收进台前调度左侧」；把刚点开的窗口按标题栏拖到外框中央 → 出「拖入融合」，停稳后「松开加入」；从台前调度左侧条直接拖一个缩略图到外框中央 → 同样出提示并加入，原位是窗口原来的大小；融合里被收到左侧的成员，把它的缩略图拖到中央 → 切到它，之后它和当前窗口能左右横排（进入融合约 1.5 秒后，不在当前组的成员由 Toskr 替你把缩略图拖到中央编进来，光标慢慢滑过去再回原处，舞台中间偏上出提示框「正在加入当前组 · 请勿移动鼠标」，写着正在加哪个应用和进度，加完收起；全部加入成功不弹气泡，有没加入的才出气泡；从总览点一个收在左侧的窗口进入也照样编；设置 › 窗口与外观 › 融合 › 台前调度 关掉「进入融合时自动编组」后进入不再拖；没编进来的成员左栏角标是主色、提示「不在当前组」，从左栏拖它到舞台或右键「加入当前组」→ 同样替你拖，之后再拖一次即横排；整个融合都在左侧时拖，融合先换回前面、气泡说再拖一次）；横排时拖着其中一个窗口、光标出了外框再松手 → 回到单窗，留在外框里的那个在前（只露出窗口边、光标还在框里不算）；拖着它越过两扇的分隔线 → 舞台上两块落点滑到对侧（「松开换到右侧 / 换到左侧」），松手两扇互换、各自宽度不变；融合 ▾ 菜单点「融合介绍」→ 介绍出来（菜单开着时侧脊不收回）；切到融合外的应用后点「融合介绍」→ 融合换回前面并出介绍，出不来时气泡说明原因；介绍「拖动」那一步多一行台前调度提示；点回融合里的应用 → 窗口回到舞台原位、大小不变；退出融合 → 各窗口回到进入前的大小，没有被压成最小尺寸
33. 融合外框最大化：分别用 ① 双击外框任一边或角 ② 双击左栏图标下方、侧脊按钮下方的留白（双击时鼠标轻微抖动也要生效） ③ ∨ →「最大化」④ 设置 › 快捷键 › 融合 › 最大化 / 还原里录的组合键 → 外框铺满所在屏幕（留出菜单栏和程序坞），∨ 菜单里变成「还原」，再做一次回到原来的位置和大小，日志有「融合: 双击留白最大化」「融合: 快捷键还原」这类行；按住 ⌥ 点当前成员的绿灯把它最大化，或按住标题栏把它拖到屏幕顶部 → 外框铺满，再双击留白回到最大化 / 拖动之前的位置和大小（不是默认居中，也不是松手时的位置）；最大化着退出融合，再从上次融合打开，外框仍铺满，双击留白回到最大化之前的大小；∨ 融合选项 › 铺到屏幕 › 左半边 / 右半边 / 居中（屏幕的 80%）各点一次，外框到位、当前那块打勾，横排时也一样；铺右半边时最小宽度大的应用（如部分 IDE）外框右缘贴屏幕右缘不伸出；最大化 / 还原 / 铺到屏幕时外框先在约 0.2 秒内长到目标（洞里盖着底色），窗口随后落进去，应用不肯改大小时外框退回原样
34. 融合开着时从面板打开笔记 → 停进舞台成为横排的一扇（日志「融合: 横排」）；拖左上角 ⠿ 到右栏 → 出「松开暂存到右栏」，松手笔记藏起、右栏多一格（点暂存按钮收回时笔记的图立即飞向右栏那一格，那一格等图落地才弹出）；点那一格放回舞台；切到横排外的窗口 → 左栏横排那一格变成叠放图标仍在（日志「收成一页」），点它按原比例恢复（日志「恢复一页横排」）；右键它「拆开横排」后各扇回到各自一格
35. 在融合总览勾选 3 扇 → 拖底部预览调序、拉分隔线调宽，取消时实际窗口不动。确认后从左栏把第 4 扇拖到中间窗格中央 → 预告被替换的应用，松开后原窗口回左栏。新窗不接受原宽度时恢复原布局。拖到缝隙则优先插入。
36. 右键横排分隔线 →「单独看」→ 左栏悬停叠放图标能看到原比例，点按恢复。另建一页，存为默认组合，退出再进入 → 两页均保留，缺少一扇时其他页仍可用。总览按住 ⌘，同页共用左栏序号，重复按键轮换。
37. 给同一应用的两扇空白文档分别右键「放入待发」→ 工具中调序、移除、核对。切到目标的第一步不发送。取消预检后保留待发。修改或删除源卡、关闭目标再开同名窗口，均不能直接发送。更新卡片或重选目标后再经预检，仅清除成功的一组。
38. 在第二步编辑手填条件，切窗再返回 → 工具中「继续编辑」恢复步骤和等待时间，样例与试读内容清空，范围和动作须复核。另测「丢弃草稿」和另一窗口改动原规则，避免覆盖。
39. 在同一区域添加两条复制规则，点「一起试跑」，输入能同时命中的一行 → 后一条显示不覆盖。试跑调序后结果随之变化，剪贴板和已保存顺序保持原样。启用时屏幕已有匹配只报「未复制」，点击状态点查看「最近判断」，同一读法下新命中写入后才显示「已复制」。
40. 两个窗口分别产生执行记录，其中一个模拟失败 → 工具的「执行记录」选「全部窗口」和「只看失败」→ 展开详情，验证同名来源编号、已关闭提示及切换前停止流程提示。全程不自动重试，列表不显示正文或网址。
41. 秒切工作台：设置 › 窗口与外观 › 融合 › 秒切工作台 指定工作组合、加两个要隐藏的应用；设置 › 快捷键 › 融合 › 秒切工作台 保持默认的 ⇧⌘G；放着音乐、钉一张图。① 融合里并排两扇（含一条停靠的笔记）时按 → 静音，名单里的应用和钉图消失，工作组合铺满屏幕，不开选窗和总览，键盘在工作组合的当前窗口上；再按一次 → 原来的窗口、比例、当前窗口、笔记、钉图和声音都回来，日志有「秒切工作台: 切过去」「秒切工作台: 还原声音=true」 ② 没开融合、最前面是名单里的应用时按 → 同样切过去，再按后它回到最前面 ③ 切过去之后自己开声音再切回 → 声音不变；输出换成 HDMI / DisplayPort 再按 → 气泡「当前输出设备无法静音」，其余照常 ④ 在工作台上 `pkill -9 -x "Toskr Native"` 再打开 → 藏着的应用显示回来、声音还原 ⑤ 名单里的应用在全屏 Space、以及右键菜单开着时各按一次，记下实际表现 ⑥ 不指定工作组合、也没有要隐藏的应用（或关掉总开关）时，访达里 ⇧⌘G 照常是「前往文件夹」，设置 › 快捷键 这一行写「指定工作组合或要隐藏的应用后生效」；指定之后不用重启就能切，访达的「前往文件夹」、浏览器和 Toskr 详情页的「查找上一个」不再收到这个键（详情页里改用 ⇧↵） ⑦ 改录 ⌃⌥J → 只有 ⌃⌥J 有反应，⇧⌘G 还给访达；再点录制框按 ⌫ → 恢复 ⇧⌘G ⑧ 在工作台上关掉总开关 → 先切回原现场，之后 ⇧⌘G 还给访达 ⑨ ⌘K 和融合选项 ▾ 里的「秒切工作台」能切过去，切过去后两处都变成「切回原现场」
42. 专注自动锁社交：设置 › 窗口与外观 › 融合 › 专注自动锁社交 打开开关、指定心流组合、加两个聊天应用（一个角标是数字，一个只有红点）。① 融合里并排两扇（含一条停靠的笔记）、聊天在其中时，给任务点「开始专注」→ 切到心流组合，聊天应用消失，不开选窗和总览，菜单栏不亮紫点，日志有「专注: 锁上」 ② 专注中换一个任务开始 → 窗口不动；用手机给自己发 3 条，点「结束」→ 气泡「已结束专注 · 期间有 3 条聊天消息」，原来的窗口、比例和笔记都回来；只让红点应用来消息 → 气泡是「… 有新消息」；没有新消息、或关掉辅助功能授权 → 「聊天已放回原位」，不出现「0 条」 ③ 时长设 1 分钟等到点（隐身模式开着也要弹）→「专注结束，休息 5 分钟 · …」，只弹这一条 ④ 清掉心流组合再来一次 → 融合不拆，只藏聊天；聊天原在并排里的，结束后回到并排、比例不变 ⑤ 专注中按秒切工作台，等到点 → 聊天不露出来，气泡不提应用名；再按一次切回 → 专注前的窗口和聊天一起回来；先按秒切工作台、在工作台上开始专注再切回 → 聊天仍藏着，专注结束后它回到原来的融合里 ⑥ 专注中 `pkill -9 -x "Toskr Native"` 再打开 → 藏着的聊天显示回来（专注和专注前的现场不恢复） ⑦ 核对漏消息条数与聊天应用自己的未读数，记下角标不准的应用
43. 现场封存与恢复：设置 › 快捷键 › 融合 › 封存当前现场 录组合键；融合里并排两扇并停靠一条笔记（比例调成不对半）、暂存一条笔记、开焦点模式，钉两张图，其中一张滚轮缩放到 150%、透明度 60%。① 按快捷键 → 气泡「已封存现场：<当前窗口标题>」，融合退出，里面的应用、笔记和钉图都从屏幕上消失，别的应用不受影响，日志有「现场: 封存」且不含标题 ② 没开融合时从面板的融合选项 ▾「现场快照…」和 ⌘K「打开现场快照」都能打开抽屉；卡片有色条、名称、「时间 · N 个窗口」和笔记 / 钉图数；点卡片 → 窗口、比例、当前窗口、焦点模式、两条笔记回来，钉图的位置、150%、60% 都不变，卡片消失 ③ 封存一个现场后另开一份融合（两边共用一个应用），从侧脊「现场」格打开抽屉点卡片 → 现在这份自动成为新卡片，共用的应用不闪一下，其余应用藏起；再点新卡片能换回去 ④ 封存后从程序坞叫出应用、关掉其中一扇窗口再恢复 → 其余照常，气泡「已恢复「…」，有窗口没找到」 ⑤ 悬停卡片改名、删除 → 只放出没有别的卡片要藏着的应用，气泡「撤销」后卡片和钉图都还能恢复 ⑥ 秒切工作台期间、专注切到心流组合期间封存或恢复 → 只出气泡说明，窗口不动；恢复到一半按秒切工作台 → 切过去，卡片还在 ⑦ 有卡片时 `pkill -9 -x "Toskr Native"` 再打开 → 藏着的应用显示回来，抽屉里卡片还在、能恢复；正常退出再打开也一样 ⑧ 拔掉外接屏后恢复封存在那块屏上的现场 → 钉图落在还在的屏幕上；台前调度开着、应用在全屏 Space 时各封存恢复一次，记下实际表现 ⑨ 给钉图开着「编辑标注…」时封存、或恢复另一个现场 → 只出气泡「钉图正在标注，请先完成或关闭标注窗」，窗口不动；✓ 完成后再封存，恢复出来的是标注后的图 ⑩ 打开「启动时恢复上次融合」，封存后退出再打开 → 不再自动打开那份融合，抽屉里卡片还在

## 发版后

按 `CLAUDE.md`「发版后必须验证」四步做（诊断日志自报版本、`./script/verify-release.sh`、DMG 校验、更新链路）。其中更新链路的实机动作：

- 上一正式版启动 → 弹「发现新版本」→ 更新弹窗写「将从 vA 更新到 vB」并列出时间线 → 设置 → 关于 能下载、安装、重启；重启后诊断日志见「启动 v<新版本>」，约 8 秒后气泡「已更新到 vB · 点击查看新内容」
- 旧 Tauri 版点「更新」后打开的是原生版：数据都在、不弹钥匙串授权框、辅助功能 / 输入监控授权仍有效
- DMG 挂载后同时有 `Toskr.app` 和指向 `/Applications` 的快捷方式

## 已由自动化覆盖（发布前跑 `cd native && go test ./...`）

触发与捕获

- 双击判定：两击间打字、夹杂其他键、按住过长、带其他修饰键、间隔超时都不触发，间隔可配置 — `TestDoubleTapTriggers` `TestTypingBetweenTapsCancels` `TestOtherKeyDuringTapRejects` `TestLongHoldRejects` `TestShiftWithOtherModifierRejects` `TestGapTimeoutRejectsAndRestarts` `TestConfigurableGap`
- 划词捕获后还原原剪贴板、复制无效时改用辅助功能读取、无选中交给面板开关；迟到的复制不覆盖、不入库 — `TestCaptureViaCopyRestoresOriginalClipboard` `TestCaptureFallsBackToAXWhenCopyDoesNothing` `TestCaptureNothingSelected` `TestPropLateCopyRestoredNotIngested`
- 同分组同正文去重并置顶；连续捕获 ×N、「已存在」可定位 — `TestAddDedupesWithinSectionAndMovesToTop` `TestHUDStreakTargetAndStealthUndo`
- 隐身模式：非 warn 气泡静默，warn 照常显示 — `TestStealthSilencesNonWarn`

列表与面板

- 删除、合并、清理已完成可撤销并回到原位；已完成沉底折叠 — `TestDeleteWithUndo` `TestDeleteRestoreKeepsPosition` `TestCmdClickMultiSelectThenMergeWithUndo` `TestDoneFoldAndClearWithUndo`
- ⌘F 搜索命中计数、高亮、关闭清空；过滤词 — `TestSearchCountAndHighlight` `TestSearchFilters`
- 键盘拖拽排序（Space 拾起、↑↓ 跨组、Esc 回原位）、卡片右键与快捷键 — `TestKeyboardDragReorder` `TestCardMenuAndKeys`
- 拖拽排序、拖进分组、悬停折叠组自动展开 — `TestDragReorderNotesAndTasks` `TestDragHoverExpandsCollapsedGroup`
- 页签拖动重排、⌘←→ / ⌃Tab 切换、双击页签焦点回到第一张 — `TestTabsOrderDragAndDoubleClick`
- ⌘K 命令面板；底部快捷键提示随状态变化 — `TestCommandPalette` `TestKeyHintsFollowState`
- 卡片右键菜单分区、自定义开关与排序 — `TestCardMenuConfig` `TestCardMenuSettings`
- 输入框草稿与所选分组跨重启保留 — `TestDraftPersistsAcrossRestart`

投递

- 粘贴后 1.5s 还原剪贴板、目标不在前台就中止、每段前核对前台、焦点漂走不回车、目标到前台后等 180ms 再粘 — `TestDeliverPastesAndRestores` `TestDeliverAbortsWhenTargetNotFront` `TestDeliverStopsOnFocusDrift` `TestDeliverSettlesBeforePaste` `TestPropDeliverKeysOnlyReachTarget`
- 发送期间用户复制了新内容：不还原并给 info 气泡 — `TestDeliverDoesNotClobberUserCopyDuringRestoreWindow` `TestPropClipRestoreSkipTold`
- 发送失败唤回面板、目标不变 — `TestPropFailedSendRevealsPanel`
- 连点 / 连按只投递一次 — `TestPropDeliverOnceWhileInFlight` `TestQuickDoubleClickSendsOnce`
- 有图读不出时整条不发、不标完成 — `TestPropSendNeverDropsImagesSilently`
- 没有目标时 warn — `TestSendWithoutTargetWarns`
- 图片说明进正文、图文交错顺序、输出格式（代码块 / 去 Markdown）、粘贴后回车 — `TestSendImageCardWithCaption` `TestSendMixedCardInterleaved` `TestFormatForDelivery` `TestDeliverWithEnterAndImage`
- 卡片底缘发送状态带：发送中 → 回执 → 撤销完成，失败转「发送未完成」 — `TestDeliveryBandLifecycle`
- 「同时发到…」菜单在指针离开后仍生效 — `TestDetailFanoutMenuChosenAfterPointerLeft`

预检、隐私与发送方案

- 命中敏感项先拦截，替换为占位符后发送、原卡不改；逐项 / 同类替换与三档隐私策略 — `TestPreflightBlocksUntilConfirmedAndRedacts` `TestPreflightPerItemAndPolicies` `TestPreflightConfirmRawWarnOnly`
- 「检查后发送…」无命中也先展示内容 — `TestCheckSendShowsPayloadFirst`
- 编辑最终正文、恢复自动组装、空内容不能发；发送后保留面板只作用这一次；Esc 取消不清勾选 — `TestPreflightEditFinalText` `TestPreflightRebuildAndEmpty` `TestPreflightKeepPanelOverride` `TestEscCancelsPreflight`
- 预检期间源卡被改 / 被删不发；目标重启不发；临时方案待确认不发 — `TestPropPreflightStaleSourceNotSent` `TestDraftTargetChangedBlocksSend` `TestStaleProfileBlocksSend`
- 超出扫描上限的内容不外发 — `TestSendBlocksUnscannableNote` `TestDeliverBlocksUnscannableText`
- 扫描规则（邮箱、IP、电话、自定义字段、总开关） — `TestScanIPv4AndEmail` `TestScanPhoneCases` `TestScanCustomFields` `TestScanRulesSwitches` `FuzzScan`
- 图片隐私检查覆盖每张图、遮挡后发副本、干净自动继续与失败策略 — `TestImagePreflightScansEveryImage` `TestImagePrivacyMaskAndSend` `TestImagePrivacyCleanAutoSendsAndFailurePolicy`
- 可逆化名：词典、发送前替换、预检逐项还原、命中加入词典、选词加入词典 — `TestAliasDictionaryFlow` `TestPreflightAliasRevert` `TestPreflightFindingToDictionary` `TestSelBarAddAlias`
- 回复卡恢复占位符（凭据类不还原） — `TestRestoreReplyPlaceholders`
- 发送方案匹配、终端命中「终端（安全）」、快速切换临时方案与绑定、粘贴规则页 — `TestResolveProfile` `TestSendProfilesQuickSwitchAndPolicies` `TestPasteRulesInspector`

AI、最近发送与统计

- AI 设置（预设、模型列表、测试连接、删除密钥）、AI 请求隐私闸、拒绝缺密钥与明文 HTTP — `TestAISettings` `TestAIAuthorizeGate` `TestRewriteRejectsMissingKeyAndPlainHTTP`
- 速记 ✨ 建任务、失败按原文建；拆子任务 — `TestTaskQuickAddAI` `TestSplitSubtasks`
- 最近发送抽屉、回复候选与关联 — `TestRecentDeliveryDrawer` `TestDeliveriesLinkUnlinkAndPersist`
- 回复检查（本地规则、AI 深度检查、存为笔记、问题进预检） — `TestVerifySheetFlow`
- 使用概览：统计、开关、清除 — `TestOutcomeSettingsSection` `TestAggregateOutcomes` `TestRecordOutcomeRespectsSwitchCapAndClear`
- 安全发送演练、暂停后从原步骤继续 — `TestSafeRehearsalFlow` `TestRehearsalPauseSkip` `TestOnboardingPauseResumeKeepsStep`

数据

- 数据文件加密、权限 0600、换密钥显式报错；媒体加密去重，回收只删过了宽限期且没被引用的 — `TestPersistedFileIsEncryptedAndReloads` `TestMediaDedupEncryptedAndGC` `TestPropGCMediaKeepsReferencedAndYoung`
- 数据目录迁移 / 加载计划；自定义目录没接上时只读、不写盘 — `TestDataDirSwitch` `TestDataDirMissingHoldsReadOnly` `TestPropHoldNeverTouchesDisk`
- 数据文件被外部修改：只读横幅、重新加载 / 另存恢复副本、修改给 warn；更新版本写入的数据只读 — `TestExternalModificationConflict` `TestConflictBannerReloads` `TestReadOnlyEditWarns` `TestNewerSchemaIsReadOnly`
- 备份：合并导入先写恢复点、整份恢复、所有引用的媒体都进备份、拒绝压缩炸弹；旧 JSON 合并导入 — `TestBackupRoundTripMergesAndWritesRecoveryPoint` `TestReplaceFromBackup` `TestPropBackupCarriesEveryReferencedMedia` `TestPropBackupImportIgnoresExtrasAndRejectsBombs` `TestLegacyJSONImport`
- 定期自动备份与保留份数、恢复点轮转与恢复 — `TestAutoBackupRun` `TestAutoBackupScheduleAndPrune` `TestRecoveryPointsDedupRotateAndRestore`
- 正式版接续旧版数据与旧版自定义目录 — `TestAdoptLegacyData` `TestInheritLegacyDataDir`

详情窗

- 编辑态 Esc / ⌘⏎ 保存并可撤销、清空不能保存 — `TestDetailEditEscAndCmdEnterSave`
- 拖入 / ⌘V 图片追加并可撤销；拖进编辑器按落点插入 — `TestDetailDropAndPasteImages` `TestDropIntoDetailDraft`
- 看图滚轮缩放、拖动平移、双击复位 — `TestDetailImageZoomPan`
- 标签上限 8 个、去重、去前导 # — `TestSetTagsLimits`
- 选中工具条 — `TestDetailSelectionToolbar`

提醒、账单与日历

- 订阅自动滚到下一期并记账、提前提醒同档不重复、信用卡标记已还、只按活跃订阅算月均 — `TestBillsRollForwardAndRemind`
- 订阅子视图：空态、服务目录、确认表单、标记已还、撤销 — `TestBillsSubviewFormPayAndUndo` `TestBillFormSelects` `TestBillDefaultRemind`
- 开始日期补记往期、消费统计与分析、汇率折算 — `TestAddBillBackfill` `TestBillStats` `TestBillInsightStats` `TestBillAnalyticsSheet` `TestParseRatesAndConverter`
- 任务页筛选与月历按天添加 — `TestTaskFilterAndCalendar`
- 「今天」日程排序；提醒事项三方合并、冲突以 Toskr 为准、导入不重复 — `TestTodayCalendarEvents` `TestPlanRemindersThreeWay` `TestReminderSyncRoundTrip`

截图

- 选区拖动 / 缩放 / 微调、标注撤销与选中调整、出图像素与圆角阴影、取色复制 — `TestShotDragResizeAndNudge` `TestShotDrawUndoAndEditShape` `TestShotExportPixelsAndFrame` `TestShotLoupeAndCopyColor`
- 文字与批注编号、批注说明写进卡片备注；⏎ 换行、⌘⏎ / Esc / 完成钮收尾，文字末尾空行不留，多行说明续行缩进 — `TestShotTextAndCallout` `TestShotTextTrailingNewlineTrimmed` `TestCalloutNumbering` `TestCalloutPrompt` `TestCalloutNumbersAndPromptInClip`
- 存入「剪贴」/ 存入分组 — `TestShotSaveStoresClipWithCaption` `TestShotSectionButton`
- ⌥⏎ / ⌥ 双击 / 工具条「在编辑窗中打开」转标注窗（不先入库、标注带过去可再编辑、不重复加圆角阴影，标注窗 ✓ 才存入「剪贴」）；普通双击仍直接存入 — `TestShotAltEnterOpensEditor` `TestShotAltDoubleClickOpensEditor` `TestShotEditButtonOpensEditor`
- 标注窗没出图就关（Esc / ✕ / 标题栏）：未存的截图或有标注时气泡可撤销、原样重开；截图前面板开着时存入或关窗后恢复面板 — `TestShotEditorEscUndoAndRestorePanel` `TestLongEditorEscUndoOnlyWhenSomethingLost` `TestLongEditorDiscardVisibleInStealth`（隐身下改走 warn 照样可见）
- 长截屏拼接（连续、吸顶 / 吸底只留一次、往回滚不重复、快滚不漏） — `TestPlainPageStitchesContiguously` `TestStickyHeaderAndFooterKeptOnce` `TestManualScrollBackDoesNotDuplicate` `TestFastScrollOnSparsePageNeitherDuplicatesNorSkips`
- 钉图缩放、标注写回钉图、标注窗裁剪保存 — `TestPinWheelZoom` `TestLongEditorWritesBackToPin` `TestLongEditorDrawCropAndSave`
- 图内翻译先走本机、缺语言包时的提示与改用 AI；本机翻译状态行 — `TestTranslateTextsLocalFirstThenFallback` `TestLocalTranslateStatusRow`
- 区域截图总开关、截图时隐藏 Toskr、「截图」子页签 — `TestScreenshotEnableAndHideSelf` `TestCaptureScreenshotSubpage`

设置、权限与更新

- 权限页只列已开启功能需要的权限、权限横幅判定 — `TestFeatureSwitchesAndPermissions` `TestPermissionBanner`
- 快捷键页只放按键录制、冲突拒绝；「高级」折叠且可搜索 — `TestShortcutsPageOnlyKeys` `TestHotkeyRecorderAndCaptureSettings` `TestSettingsAdvancedFold`
- 更新弹窗时间线、跳过此版本、更新后「新版本内容」只提醒一次、静默检查 — `TestUpdateDialogTimeline` `TestSkipUpdate` `TestWhatsNewAfterUpdate` `TestSilentUpdateNotifiesOnce` `TestAboutRowsManualInstallAndLinks`
- 贴边 / 失焦规则（快捷键唤出保护、保持展开不入坞、拖动中失焦不收）与伴随停靠位计算 — `TestShortcutHoldBlocksEdgeHide` `TestPinnedFreeMoveNoEdgeHide` `TestBlurDuringDragDefersHide` `TestCompanionFollowsFrame` `TestCompanionSwitch`

## 签名与授权备注

打包用钥匙串里的自签证书「Toskr Dev Signing」（`native/mygo.json` 的 `macos.signingIdentity`），同一证书重新编译不用重新授权辅助功能 / 输入监控。换机器时先在钥匙串建同名代码签名证书并信任，否则需在系统设置里删掉旧条目重新授权。
