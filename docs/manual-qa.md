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
14. 能撤销的 HUD 气泡一弹出就有「撤销」，点击恢复；✕ 在鼠标移上去后才出现（任务到期的气泡一直有）；鼠标移开后气泡不挡下面应用的点击。开隐身模式后捕获只入库不出气泡，发送失败的 warn 仍显示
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
27. 融合成员暂时离开：按 Alma 的显示 / 隐藏快捷键、点某个成员的黄色按钮最小化、把一个成员挪到别的桌面 → 都留在融合里，右栏标「已隐藏」/「其他桌面」，外框不缺位；点右栏图标或再按快捷键能切回原位；诊断日志里没有「分离（窗口被隐藏或最小化）」「窗口已放回原位」。退出一个成员应用后退出融合，再点融合图标 → 它被自动启动并回到原来的位置。在融合里的访达（或文本编辑、终端）窗口里 ⌘T 开几个标签页来回切 → 左栏始终只有一格、不出「其他桌面」角标，外框和横排不散，日志有「换了标签页」；再 ⌘W 逐个关掉，直到只剩一页 → 一直留在融合里、不换当前窗口，横排不散，日志没有「窗口已关闭」；关掉最后一页才离开
28. 默认组合：融合菜单「存为组合…」存一份 →「切换到组合」›「管理组合…」→ 停到那一行点星标 → 退出融合 → 点融合图标打开的是它（成功时不弹气泡，有窗口打不开才出 warn 气泡）；再点星标取消，点融合图标回到上次融合。旧版存过默认组合的，更新后组合列表里多一份「默认」，星标已亮
29. 融合中用快捷键 / 双击触发键叫出主面板，点外框外别处 → 面板收回（日志依次有「开关面板快捷键」「面板失焦」「侧脊收回」）；融合中 ≡ 菜单和 ⌘K 里没有「保持面板展开」，⌘P 不起作用；融合中切到推推（不在融合里）→ 右栏仍在外框旁，「完整」右上角是推推的小图标，悬停展开，目标行是推推，发一条卡片 → 推推收到，日志「check=verified」，没有「粘贴前键盘在 Toskr 的…上」之后仍在 Toskr 的记录
30. 融合中锁屏，后台 `pkill -x Toskr` 后解锁再打开 → 日志有「锁屏退出，保留 N 个窗口的归位记录」「等待解锁后归位」，各窗口回到进入融合前的位置
31. 区域提醒：在融合窗口里框选一块区域，匹配条件写一段会出现的文字，动作选「粘贴笔记」到一次性 TextEdit 文档，先试跑再启用；让区域出现匹配文字 → 只执行一次、不重复粘贴；配了 Bark 时手机收到通知，试跑不发 Bark。「AI 生成」用一句话生成整条规则，预览后要手动启用才生效
32. 台前调度开着（控制中心 → 台前调度）：融合 2～3 个窗口 → 点左侧条里融合外的应用 → 融合里的窗口被收到左侧，外框不跳、不变大小，右栏标「在台前调度」，日志有「收进台前调度左侧」；把刚点开的窗口按标题栏拖到外框中央 → 出「拖入融合」，停稳后「松开加入」；从台前调度左侧条直接拖一个缩略图到外框中央 → 同样出提示并加入，原位是窗口原来的大小；融合里被收到左侧的成员，把它的缩略图拖到中央 → 切到它，之后它和当前窗口能左右横排（进入融合约 1.5 秒后，不在当前组的成员由 Toskr 替你把缩略图拖到中央编进来，光标慢慢滑过去再回原处，舞台中间偏上出提示框「正在加入当前组 · 请勿移动鼠标」，写着正在加哪个应用和进度，加完收起；全部加入成功不弹气泡，有没加入的才出气泡；从总览点一个收在左侧的窗口进入也照样编；设置 › 窗口与外观 › 融合 › 台前调度 关掉「进入融合时自动编组」后进入不再拖；没编进来的成员左栏角标是主色、提示「不在当前组」，从左栏拖它到舞台或右键「加入当前组」→ 同样替你拖，之后再拖一次即横排；整个融合都在左侧时拖，融合先换回前面、气泡说再拖一次）；横排时拖着其中一个窗口、光标出了外框再松手 → 回到单窗，留在外框里的那个在前（只露出窗口边、光标还在框里不算）；拖着它越过两扇的分隔线 → 舞台上两块落点滑到对侧（「松开换到右侧 / 换到左侧」），松手两扇互换、各自宽度不变；融合 ▾ 菜单开着时侧脊不收回；设置里「融合介绍」点「重看」→ 介绍出来，前面是融合外的应用时融合先换回前面再出介绍，出不来时气泡说明原因；介绍「拖动」那一步多一行台前调度提示；点回融合里的应用 → 窗口回到舞台原位、大小不变；退出融合 → 各窗口回到进入前的大小，没有被压成最小尺寸
33. 融合外框最大化：分别用 ① 双击外框任一边或角 ② 双击左栏图标下方、侧脊按钮下方的留白（双击时鼠标轻微抖动也要生效） ③ 指针停在左栏最上面的视图按钮上 → 右边小卡下排「最大化」④ 设置 › 快捷键 › 融合 › 最大化 / 还原里录的组合键 → 外框铺满所在屏幕（留出菜单栏和程序坞），小卡里变成「还原」，再做一次回到原来的位置和大小，日志有「融合: 双击留白最大化」「融合: 快捷键还原」这类行；按住 ⌥ 点当前成员的绿灯把它最大化，或按住标题栏把它拖到屏幕顶部 → 外框铺满，再双击留白回到最大化 / 拖动之前的位置和大小（不是默认居中，也不是松手时的位置）；最大化着退出融合，再从上次融合打开，外框仍铺满，双击留白回到最大化之前的大小；小卡下排 左半边 / 右半边 / 居中（屏幕的 80%）各点一次，小卡收起、外框到位，再停上去当前那格是选中态，横排时也一样；点完不点窗口直接打字，字进当前应用；视图按钮的图标不变，直接点仍是开关总览；铺右半边时最小宽度大的应用（如部分 IDE）外框右缘贴屏幕右缘不伸出；最大化 / 还原 / 铺到屏幕时外框先在约 0.2 秒内长到目标（洞里盖着底色），窗口随后落进去，应用不肯改大小时外框退回原样
34. 融合开着时从面板打开笔记 → 停进舞台成为横排的一扇（日志「融合: 横排」）；拖左上角 ⠿ 到右栏 → 出「松开暂存到右栏」，松手笔记藏起、右栏多一格（点暂存按钮收回时笔记的图立即飞向右栏那一格，那一格等图落地才弹出）；点那一格放回舞台；切到横排外的窗口 → 左栏横排那一格变成叠放图标仍在（日志「收成一页」），点它按原比例恢复（日志「恢复一页横排」）；右键它「拆开横排」后各扇回到各自一格
35. 在融合总览勾选 3 扇 → 拖底部预览调序、拉分隔线调宽，取消时实际窗口不动。确认后从左栏把第 4 扇拖到中间窗格中央 → 预告被替换的应用，松开后原窗口回左栏。新窗不接受原宽度时恢复原布局。拖到缝隙则优先插入。
36. 右键横排分隔线 →「单独看」→ 左栏悬停叠放图标能看到原比例，点按恢复。另建一页，存成一份组合并设为默认，退出再进入 → 两页均保留，缺少一扇时其他页仍可用。总览按住 ⌘，同页共用左栏序号，重复按键轮换。
37. 给同一应用的两扇空白文档分别右键「放入待发」→ 工具中调序、移除、核对。切到目标的第一步不发送。取消预检后保留待发。修改或删除源卡、关闭目标再开同名窗口，均不能直接发送。更新卡片或重选目标后再经预检，仅清除成功的一组。
38. 在第二步编辑手填条件，切窗再返回 → 工具中「继续编辑」恢复步骤和等待时间，样例与试读内容清空，范围和动作须复核。另测「丢弃草稿」和另一窗口改动原规则，避免覆盖。
39. 在同一区域添加两条复制规则，点「一起试跑」，输入能同时命中的一行 → 后一条显示不覆盖。试跑调序后结果随之变化，剪贴板和已保存顺序保持原样；点「采用这个顺序」才存下，气泡里能撤销。启用时屏幕已有匹配只报「未复制」，点击状态点查看「最近判断」，同一读法下新命中写入后才显示「已复制」。
40. 两个窗口分别产生执行记录，其中一个模拟失败 → 工具的「执行记录」选「全部窗口」和「只看失败」→ 展开详情，验证同名来源编号、已关闭提示及切换前停止流程提示。全程不自动重试，列表不显示正文或网址。
41. 秒切工作台：设置 › 窗口与外观 › 融合 › 秒切工作台 指定工作组合、加两个要隐藏的应用；设置 › 快捷键 › 融合 › 秒切工作台 保持默认的 ⌥⇧D；放着音乐、钉一张图。① 融合里并排两扇（含一条停靠的笔记）时按 → 静音，名单里的应用和钉图消失，工作组合铺满屏幕，不开选窗和总览，键盘在工作组合的当前窗口上；再按一次 → 原来的窗口、比例、当前窗口、笔记、钉图和声音都回来，日志有「秒切工作台: 切过去」「秒切工作台: 还原声音=true」 ② 没开融合、最前面是名单里的应用时按 → 同样切过去，再按后它回到最前面 ③ 切过去之后自己开声音再切回 → 声音不变；输出换成 HDMI / DisplayPort 再按 → 气泡「当前输出设备无法静音」，其余照常 ④ 在工作台上 `pkill -9 -x "Toskr Native"` 再打开 → 藏着的应用显示回来、声音还原 ⑤ 名单里的应用在全屏 Space、以及右键菜单开着时各按一次，记下实际表现 ⑥ 一次融合都没开过、工作组合和要隐藏的应用也都没指定（或关掉总开关）时，文本编辑里 ⌥⇧D 照常打出「Î」（ABC 输入法），设置 › 快捷键 这一行写「打开过一次融合后生效」；开过一次融合之后不用重启就能切，访达的「前往文件夹」、浏览器和 Toskr 详情页的「查找上一个」⇧⌘G 照常可用 ⑦ 改录 ⌃⌥J → 只有 ⌃⌥J 有反应，⌥⇧D 不再切换；再点录制框按 ⌫ → 恢复 ⌥⇧D ⑧ 在工作台上关掉总开关 → 先切回原现场，之后 ⌥⇧D 不再切换 ⑨ ⌘K 和融合选项 ▾ 里的「秒切工作台」能切过去，切过去后两处都变成「切回原来的窗口」 ⑩ 工作组合选「现在的融合」：融合开着时按 → 现在的融合铺满屏幕（里面的私密应用分出去藏起来），桌面上其他应用全部隐藏；再按 → 比例和其他应用都回来。没开融合时按 → 打开上一次的融合，其他应用全部隐藏
42. 专注自动锁社交：设置 › 窗口与外观 › 融合 › 专注自动锁社交 打开开关、指定心流组合、加两个聊天应用（一个角标是数字，一个只有红点）。① 融合里并排两扇（含一条停靠的笔记）、聊天在其中时，给任务点「开始专注」→ 切到心流组合，聊天应用消失，不开选窗和总览，菜单栏不亮紫点，日志有「专注: 锁上」 ② 专注中换一个任务开始 → 窗口不动；用手机给自己发 3 条，点「结束」→ 气泡「已结束专注 · 期间有 3 条聊天消息」，原来的窗口、比例和笔记都回来；只让红点应用来消息 → 气泡是「… 有新消息」；没有新消息、或关掉辅助功能授权 → 「聊天已放回原位」，不出现「0 条」 ③ 时长设 1 分钟等到点（隐身模式开着也要弹）→「专注结束，休息 5 分钟 · …」，只弹这一条 ④ 清掉心流组合再来一次 → 融合不拆，只藏聊天；聊天原在并排里的，结束后回到并排、比例不变 ⑤ 专注中按秒切工作台，等到点 → 聊天不露出来，气泡不提应用名；再按一次切回 → 专注前的窗口和聊天一起回来；先按秒切工作台、在工作台上开始专注再切回 → 聊天仍藏着，专注结束后它回到原来的融合里 ⑥ 专注中 `pkill -9 -x "Toskr Native"` 再打开 → 藏着的聊天显示回来（专注和专注前的现场不恢复） ⑦ 核对漏消息条数与聊天应用自己的未读数，记下角标不准的应用
43. 现场封存与恢复：设置 › 快捷键 › 融合 › 封存当前现场 录组合键；融合里并排两扇并停靠一条笔记（比例调成不对半）、暂存一条笔记、开焦点模式，钉两张图，其中一张滚轮缩放到 150%、透明度 60%。① 按快捷键 → 气泡「已封存现场：<当前窗口标题>」，融合退出，里面的应用、笔记和钉图都从屏幕上消失，别的应用不受影响，日志有「现场: 封存」且不含标题 ② 没开融合时从面板的融合选项 ▾「管理现场…」和 ⌘K「打开封存的现场」都能打开抽屉；卡片有色条、名称、「时间 · 应用名」和笔记 / 钉图数；点卡片 → 窗口、比例、当前窗口、焦点模式、两条笔记回来，钉图的位置、150%、60% 都不变，卡片消失 ③ 封存一个现场后另开一份融合（两边共用一个应用），点侧脊「现场」格、在弹出的卡片里点它 → 现在这份自动成为新卡片，共用的应用不闪一下，其余应用藏起；再点新卡片能换回去 ④ 封存后从程序坞叫出应用、关掉其中一扇窗口再恢复 → 其余照常，气泡「已恢复「…」，有窗口没找到」 ⑤ 悬停卡片改名、删除 → 只放出没有别的卡片要藏着的应用，气泡「撤销」后卡片和钉图都还能恢复 ⑥ 秒切工作台期间、专注切到心流组合期间封存或恢复 → 只出气泡说明，窗口不动；恢复到一半按秒切工作台 → 切过去，卡片还在 ⑦ 有卡片时 `pkill -9 -x "Toskr Native"` 再打开 → 藏着的应用显示回来，抽屉里卡片还在、能恢复；正常退出再打开也一样 ⑧ 拔掉外接屏后恢复封存在那块屏上的现场 → 钉图落在还在的屏幕上；台前调度开着、应用在全屏 Space 时各封存恢复一次，记下实际表现 ⑨ 给钉图开着「编辑标注…」时封存、或恢复另一个现场 → 只出气泡「钉图正在标注，请先完成或关闭标注窗」，窗口不动；✓ 完成后再封存，恢复出来的是标注后的图 ⑩ 打开「启动时恢复上次融合」，封存后退出再打开 → 不再自动打开那份融合，抽屉里卡片还在
44. 悬停看最后的回答：设置 › 窗口与外观 › 融合 › 应用状态 打开「悬停显示最后的回答」；融合里放 Claude、Codex、Antigravity 和一个跑着 Claude Code 的终端。① 逐个悬停不在舞台上的图标约 0.3 秒 → 卡片写着状态、几分钟前、最后的回答和用时，与该窗口里实际最后一段一致；指针从图标移进卡片不消失，移开后收起，左栏「已完成」的勾还在；点「切过去」切到它 ② 悬停正在看的窗口、并排里的窗口、两个以上窗口的应用、Grok → 不出这张卡，照旧是文字提示或窗口列表 ③ Claude 有后台任务时 → 任务卡还在，回答在任务上面 ④ 刚提问、还没回话时悬停 → 只有文字提示，不显示上一轮的回答 ⑤ 日志有「悬停读最后的回答（claude，…），读到=true」，没有正文；关掉开关后悬停不再有这一行
45. 左栏的融合选项：先封存一个现场、存两份组合，融合里放两扇窗口、侧脊收着。① 点左栏底部「退出融合」上方的菜单按钮 → 菜单弹出，侧脊不展开，从上到下按现场、组合、窗口、秒切与蒙上、退出分成五组，没有「最大化」「铺到屏幕」「刷新外框颜色」「融合介绍」 ② 「切换到现场」里点一张 → 换成那个现场，刚才那份自动成为新卡片；「切换到组合」里点另一份 → 换过去，再打开时它打着勾 ③ 「封存当前现场」→ 封存并退出融合；「存为组合…」「管理现场…」→ 面板展开并能直接打字 ④ 打开菜单后按 Esc、或选「移除当前窗口」→ 不点窗口直接打字，字进当前应用 ⑤ 总览开着时点它 → 菜单照常，选中的项生效 ⑥ 把外框缩到最矮 → 按钮仍在，图标列能滚到最后一格
46. 侧脊「现场」格的卡片浮层：先封存两个现场，融合里放两扇窗口、侧脊收着。① 点「现场」格 → 左边弹出缩样卡片，面板不展开；点一张 → 换过去，刚才那份成为新卡片 ② 打开后从格子斜着划到最下面一张 → 不收；划到舞台中央停一下、或点一下应用窗口 → 收起，原来浮层盖住的地方能正常点，直接打字进当前应用 ③ 再点一次格子、按 Esc → 收起；「管理」→ 展开面板里的抽屉，能改名、删除 ④ 让别的应用的窗口压在外框边上、或前台是融合外的应用时点「现场」格 → 直接打开抽屉 ⑤ 卡片多到放不下时能滚动
47. 换到下一份组合：存三份组合（其中一份有个没开着的应用），设置 › 快捷键 › 融合 › 下一份组合 录 ⌃⌥\。① 融合开着时按 → 按列表顺序换到下一份，不弹选窗、总览和面板，气泡写「已切到「…」 · 再按到「…」」，键盘在新的当前窗口上；连按几次能轮回第一份 ② 轮到有应用没开着的那份 → 应用被打开，按原来的流程进入 ③ 在秒切工作台上、专注切到心流组合时按 → 只出气泡，窗口不动；换到一半按秒切工作台 → 切到工作台，不会又被换回来 ④ 退出融合后按 → 没有反应，这个组合键照常给别的应用用
48. 玻璃底和弹窗底色：设置 › 窗口与外观 › 外观细节 › 毛玻璃背景 依次选三档，浅色、深色各看一次。① 融合里展开主面板 → 前两档透出面板后面的应用内容（第二档更清），「内容底色浓度」调低更透，第二档比平时的主面板浓一些、字不和后面的混在一起；「关」是实底 ② 展开、收回途中左缘没有一条颜色不一样的带子，滑完那一刻不闪 ③ 融合里的弹窗在三档下都是不透明的实底，后面的应用一点不透出来：侧脊的剪贴 / 笔记 / 任务 / 收件卡片、「现场」卡片、悬停左栏图标的「最后的回答」/ 窗口列表 / 任务卡、「总览 | 焦点」、「融合介绍」、提示气泡（纸色） ④ 退出融合 → 面板质感和进融合前一样；没开融合时捕获一条 → 三档下气泡都是不透明的纸色，和融合里一样 ⑤ 日志有「玻璃: 面板底 系统玻璃=true」，没有新的「玻璃: 气泡底」「玻璃: 卡片底」
49. 软件更新的五个选项（要有比本机新的已发布版本，或按 `TOSKR_UPDATE_DIR` 用本地目录当更新源）：设置 › 帮助与更新 › 关于 › 软件更新。① 默认：更新按钮、自动更新开着，间隔 30 分钟，自动下载、自动重启关着 → 有新版本时标题栏亮「更新」；关掉「更新按钮」→ 标题栏不再显示，气泡照常 ② 打开「自动下载更新」→ 已提醒过的版本马上下载，标题栏变成「重启更新」，点开后「重启并更新到 v…」直接重启，不再下载 ③ 打开「自动重启更新」、面板开着，点到别的应用里再离开 5 分钟 → 应用自己重启，面板还在，键盘仍在原来的应用（回来直接打字，字不进面板）；面板收起时重启 → 不弹面板 ④ 融合开着、专注中、开着详情窗或钉图时离开 5 分钟 → 不重启，日志写「等着重启，…，先不重启」；退出 Toskr 再打开就是新版本；封存着现场时照常重启，藏着的应用不露出来（日志「现场藏着的应用 N 个不放」「N 条接着藏」），回来点卡片能恢复；自己退出 Toskr 时仍全部放回桌面 ⑤ 间隔设 1 小时，合盖超过 1 小时再打开 → 1 分钟内检查一次；没网时检查失败 → 最多 30 分钟后再试 ⑥ 自动下载失败 → 不弹气泡，「关于」写「没下载成，稍后自动再试」，最多 30 分钟后再下；同一版本失败 3 次才提醒，之后不再自己下载，可点「更新」
50. 上一份组合与数字键直达：存三份组合，设置 › 快捷键 › 融合 里「上一份组合」录 ⌃⌥P、「数字键直达组合」按 ⌃⌥ 加任一数字（显示成 ⌃⌥1–9）。① 融合开着时按 ⌃⌥P → 反着轮，气泡写「已切到「…」 · 再按到「…」」 ② 按 ⌃⌥3、⌃⌥1 → 直接到第三份、第一份，键盘在新的当前窗口上，连着换几次都有反应；按现在这份的数字 → 只说「已经是这个组合」；⌘1–9 照旧切换左栏窗口 ③ 融合选项 ›「切换到组合」和「窗口组合」页里，每份的说明前写着它的键 ④ 删掉一份 → ⌃⌥3 不再占用，能给别的应用用；撤销删除后又能用 ⑤ 退出融合后按 ⌃⌥1 → 没有反应；日志有「占着 3 个」「占着 0 个」
51. 侧脊的单页卡片：融合里放两扇窗口、侧脊收着，剪贴、笔记、任务各有几条，给当前应用指定一个笔记文件夹。① 依次点「剪贴」「笔记」「任务」「收件」和文件夹格 → 格子旁边弹出只有那一页的卡片，侧脊留着、面板不展开，直接点另一格就换页；鼠标移出不收 ② 点卡片外的应用窗口、按 Esc、再点一次格子 → 收起，直接打字进当前应用；卡片上方和下方的空处点得到下面的应用 ③ 单击一条 → 选中；双击 → 发到标题右边「发到 …」写的应用，卡片收起、键盘在那个应用里 ④ 点图钉（或 ⌘P）后连着双击三条 → 三条都贴进去，卡片一直在，每次键盘都回到应用；点外面不收，Esc 仍收 ⑤ 从浏览器或编辑器选一段文字拖到「笔记」格 → 格子高亮、写「松开存成笔记」，松开后多一条笔记，再拖同一段只提示已存在；拖到「任务」格 → 第一行是标题，写了时间的按时间排；两种都能在气泡里撤销。卡片钉着、卡片没开各试一次 ⑥ 拖卡片下沿调高矮，三页各拖一个高度，换页和重启后各是各的；双击下沿回到默认 ⑦ 发送命中预检、按 ⌘K → 自动换成完整面板并能直接操作；点右上角展开、点「Toskr」格、按开关面板快捷键 → 打开完整面板 ⑧ 卡片开着时打开总览、截图、拖动外框 → 卡片收起；把外框缩到最矮、或把融合贴到屏幕左缘 → 点格子照旧展开完整面板 ⑨ 右键菜单、提醒时间、收到分组、停留速览、提示气泡都不被卡片边缘截断；浅色、深色各看一次 ⑩ 日志有「融合: 打开卡片 …」「融合: 收起卡片（…）」
52. 私密窗口自动蒙上：设置 › 窗口与外观 › 融合 打开「自动蒙上」，把微信加进「私密应用」。① 微信在融合里、也在融合外各试一次：鼠标移开约 3 秒 → 盖上一层磨砂；鼠标停上去约 0.2 秒 → 从鼠标处圆形擦开，路过不揭；蒙着时点一下只揭开、点击不落进微信 ② 正在微信里打字、鼠标停在别处 → 不蒙 ③ 1 分钟不碰键盘鼠标 → 蒙上 ④ 用会议软件共享整块屏幕 → 全部蒙上，停上去不揭，写着「仍要揭开」；点它只放开这一个应用；结束共享后恢复。只截一张图不触发 ⑤ 接上一块没用过的显示器或投影 → 蒙上并写「信任这块屏」，信任后再接不再蒙 ⑥ 融合开着时按 ⌃⌥M → 融合里的窗口全部蒙上，点一下放开那一扇，再按全部放开 ⑦ 拖动、缩放、切换桌面时蒙层跟着窗口，不露边；看视频满 1 分钟没动也会蒙上（已知） ⑧ 蒙上期间菜单栏不亮紫点
53. 私密窗口在融合里的名字和图标：第 52 条开着，微信在融合里且蒙着 → 左栏、焦点侧栏、总览里都是灰图标和「私密窗口」，看不到图标、窗口标题和小图；悬停左栏灰图标不出「最后的回答」；鼠标在灰图标上停住 → 换回真图标，移开又变灰；点它照常切过去
54. 下班倒计时和收工卡：设置 › 窗口与外观 › 融合 › 下班 打开「下班倒计时」，把「晚上下班」设成几分钟后。① 融合开着 → 侧脊多一格，圆环随时间走，悬停写还有多久 ② 到点 → 旁边弹出收工卡：今天各应用里跑完的 AI、还在跑的，点一行切到那个窗口 ③「封存，明早 … 叫我」→ 现场封存、桌面腾空；到第二天上班时间出气泡，点一下恢复；那时 Toskr 没开着的，下次启动后补 ④ 没开融合时到点 → 出气泡「该下班了」，点「看日报草稿」打开日报 ⑤ 正在共享屏幕、专注、截图、发送时到点 → 等忙完再出；超过 2 小时作废 ⑥ 周末和法定节假日不出现，调休上班的周末照常 ⑦ 把「中午下班」设成几分钟后 → 那一格写「午饭」，悬停两行是离午饭、离下班还有多久；到点出气泡「该吃饭了」，点一下收起，不点的半小时后自己收；之后那一格换成「下班」重新满圈
55. 日报草稿：⌘K「写日报」，或收工卡的「先看日报草稿」。① 几秒内列出「做完」「还在做」「明天」，灰字写着来自几段对话、几个任务；今天写的笔记只作为小标签列在下面，点一下才加进来 ② 改字、回车加一条、空条按退格删掉、点 ✕ 删掉，「复制日报」贴到别处 → 没有时间条和来源 ③ 没配 AI 时「用 AI 写成句子」写着去设置；配好后按钮上写着约多少字、发给哪个主机，点了才发，能停下、能改回清单 ④ 「时间条」开着用一阵 → 日报最上面出现各类用时，类别和实际相符（写代码、会议软件、聊天、浏览器里放视频），离开座位的时间空着；在设置里关掉 → 当场清空 ⑤ 关窗再打开，改过的还在；第二天打开是新的一份
56. 回一句进度：设置 › 快捷键 给「回一句进度」录一组键，点进微信、飞书各一个聊天的输入框。① 按快捷键 → 小窗出现在聊天窗口中间偏上，输入框的光标还在闪；按 1～3 或点一句 → 那句出现在输入框里，**没有发出去**，气泡写「已粘贴，回车由你按」；约 1.5 秒后剪贴板还原 ② 发送方案设成「自动按回车」时重复 ① → 仍然不发出去 ③ 打开后直接打字、点别处、⌘Tab 换应用、按 Esc、半分钟不动 → 都自动收起；收起后数字键和 Esc 在别的应用里照常 ④ 任务名里带手机号时选那一句 → 提示含敏感内容、没有粘贴，小窗还在 ⑤ 配了 AI 时点「用 AI 换个说法」→ 换成两句，写的时候原来的照样能选 ⑥ 融合里、全屏 Space 上各试一次
57. 小窗：用一个正在放视频的浏览器窗口，设置 › 快捷键 给「收成小窗」录一组键。① 按快捷键 → 窗口缩到右下角成为置顶小窗，画面照常在动，菜单栏亮录屏紫点，真窗口不在屏上，键盘到了下一个窗口；鼠标停上去才出按钮，移开只剩画面 ② 拖到任意位置松手 → 停在那里；拖到角落、边中点附近 → 中间写着吸到哪，松手吸过去；拖四边和四角 → 中间写宽高，形状不变；退出 Toskr 再打开、再收一次 → 位置、大小、在哪块屏幕都和上次一样（启动时不会自己打开小窗）③ 依次点「主窗口」、全屏、左半、右半、上半、下半、⋯ ›「弹出为独立窗口」→ 真窗口摆到对应的地方、在最前，小窗和紫点都没了；双击小窗、再按一次快捷键、⌘Tab 切到那个应用 → 都是回主窗口；点 − ＋ 时正在打字的窗口不丢键盘 ④ 点 ✕ → 窗口回原位、不抢前台，气泡上能撤销 ⑤ 收着时关掉那个窗口 → 小窗收起并提示；隐藏应用、最小化 → 写着「窗口已隐藏」，点程序坞叫它回来 → 回主窗口；在菜单栏停掉录屏 → 小窗收起、窗口放回；拔插显示器、锁屏再解锁 → 小窗还在，真窗口重新停好、不露在屏上 ⑥ 收着时 `kill -9` Toskr 再打开 → 窗口回原位 ⑦ 融合里右键左栏图标「收成小窗」→ 离开融合；再从「加入窗口」加回来 → 回到舞台，退出融合后在最初的位置 ⑧ 切到别的桌面、别的应用的全屏桌面再切回来，来回几次 → 小窗一直在、画面照常在动，真窗口始终不露面 ⑨ 私密名单里的应用收成小窗 → 画面蒙着、名字写「私密窗口」，停上去才揭开；按老板键 → 小窗消失、紫点灭，切回后都回来
58. 键盘选中直接发送、另存为取消、面板里的遮挡：① 剪贴页按 ↓ 选中一条、不勾选，按 ⌘⏎ → 发到目标应用；⌘C → 贴到别处是这一条；搜索框里打字后 ↓ 再 ⌘⏎ 同样 ② 截图遮罩里点「另存为」，在系统保存面板点「取消」→ 气泡可撤销，点开后截图和标注都在；换个文件夹存一次，再存时停在那个文件夹 ③ 发一张带手机号、密钥的截图 → 图片隐私检查的遮挡框对准那几个字，不盖住同一行别的内容
59. 捕获与剪贴的来源：① 访达里复制一张图、几张图、一个 PDF、几个文件 → 图片各成一张图片卡（标题是文件名、顺序同访达），文件收成完整路径；桌面、文稿里的文件第一次读会弹系统授权，拒绝后气泡写明去哪里允许，路径照样收下 ② Cursor、VS Code 里不选字双击 ⇧ → 开关面板，不把整行收进来；「预览」里选中一块图片双击 → 收成图片卡，没有选区时看会不会把整张图收进来
60. 发送与到期提示：① 发到反应慢的应用（Electron 聊天窗口、远程桌面）→ 贴上了就标完成；认不出的留在「需处理」，气泡和抽屉里点「已贴上，标完成」后标完成，可撤销 ② 任务和账单同时到期、正在截图时到期 → 气泡一条条出，截完图还在；气泡空处不挡下面应用的点击 ③ 点任务、账单的到期气泡 → 列表滚到那一行
61. 长截图识别：很长的聊天记录长图点「识别文字」→ 按钮显示进度，结果从头到尾都有；盾牌打码后逐段看一遍，漏掉的用马赛克手动补
62. 融合里切走停掉规则：给浏览器窗口建一条「填入 / 点击」规则并启用。① 还在等的时候切到别的窗口 → 气泡「切走后停掉「…」」，点「切回并启用」→ 回到那扇窗口、规则重新在等；并排收成一页时同样 ② 不点气泡自己切回来 → 灰点悬停写「已停止 · 几点几分 切走了窗口」③ 等它跑完或失败后不点「标为已读」就切走 → 不弹气泡，切回来结果卡还在
63. 应用状态的三种样子：设置 › 窗口与外观 › 融合。① Codex 没审核过 → 灰胶囊「等第一次上报」，悬停写改了哪个文件、备份在哪 ② 在 Codex 里运行 /hooks 审核，再发一句话 → 几秒后变绿「已接入」，左栏能看到 Codex 等确认、做完；ChatGPT 桌面端里的 Codex 再试一次 ③ 点「移除」再接入 → 回到「等第一次上报」
64. 备份密码：① 没设密码点「导出…」→ 先出小窗；「设置密码并导出」和「只在本机用，直接导出」各点一次，都是小窗先收起、再出系统存储面板；设好后再点「立即备份」不再问密码 ② 把这份备份拿到另一台电脑（或另一个 macOS 用户）导入 → 问密码，输错能重试，打开后「整份恢复」，勾着「同时带回…」→ 笔记、图片、模板、化名、共享密钥、规则都在，秘文能解开，主题和快捷键没变 ③ 新电脑上第一次安装，照 README「安装」四小步能打开应用
65. 屏缘唤回与多块屏：① 面板收进右侧屏缘后，鼠标快速划过屏缘 → 不弹出；停住约 0.2 秒 → 弹出并拿到键盘 ② 弹出后鼠标留在右上角菜单栏（面板高度之外）不动 → 不来回滑；移进面板再移走 → 约 0.6 秒后收起 ③ 接两块屏、面板设为「屏幕右侧」，在左边那块屏唤出 → 不滑到右边那块屏上，Esc 和快捷键仍能收起；设为「屏幕底部」、下面有屏时同样
66. 菜单栏菜单：① 有 4 条以上逾期任务时点开 → 最上面灰字「逾期 N 项」、最早 3 条、「查看全部」，点一条 → 面板打开并定位到它；做完一条后马上再点开 → 已拿掉 ② 开隐身模式 → 只有一行「逾期 N 项」 ③ 暂停记录 1 小时 → 写「恢复记录剪贴板 · 15:30 自动恢复」，过几分钟再点开时刻不变，鼠标停在图标上也写恢复时刻
67. 面板键盘与提示：① 长按 ⌥ → 笔记、剪贴、任务页列的键不同，横栏里排成几列，面板拉到最矮也不切字；融合开着时最上面有「融合」一组 ② 鼠标点 ☰ 后按 ↑↓ ↵ → 菜单自己响应，背后的卡不动；→ 进「位置与停靠」，← 返回 ③ Tab 到卡片左侧把手、空格拾起后打开它的详情 → 气泡「已放下」，再按 ↓ 顺序不变 ④ 勾选着卡时按全局「新建笔记」→ 输入框回来，直接能打字 ⑤ 系统设置打开「增强对比度」→ 面板和设置窗的次要文字、边线立刻变重，关掉后恢复
68. 详情窗换卡与保存：① 面板里按空格打开一张，再按 ↑↓ → 详情窗跟着换，面板仍拿着键盘；窗口位置和大小不变 ② 点一下详情窗，按 ↓ → 先滚正文，到底停一下再按才换下一张，列表里选中的也跟着走 ③ 编辑到一半直接关窗（⌘W、点红灯、点别的卡各一次）→ 出「已保存「…」」，点「撤销」回到进编辑前 ④ 新建空白笔记，打几个字停 3 秒，再全删掉关窗 → 不留下空卡
69. 剪贴与 AI：① 同一段话 10 秒内连着复制两次 → 出「已置顶 · 10 秒内复制了两次」，能撤销 ② 剪贴页点「复制」→ 那条的来源和时间不变，不会跳到最前 ③ AI 改写到一半断开网络 → 留住已收到的字，能另存、能重试；地址填错 → 写「连不上 AI 服务…」；改写途中关掉详情窗 → 提示已取消
70. 发送目标与补救：① 手动点目标条选一个应用，再切到别的应用、唤出面板 → 目标回到自动识别；在选好之后、面板收起之前切前台 → 目标不变 ② 发到一个卡住没反应的应用 → 失败提示带「重试」，应用恢复后点它能发到，5 分钟内有效 ③ 「同时发到…」三家，关掉其中一家 → 气泡写哪家没发到，点「补发 1 家」只发那一家 ④ 预检里有命中时按 ⌘⏎ → 全部替换后直接发出；刚弹出就按（误连按）不发
71. 到期与任务：① 一条、两条任务到期各一次 → 按钮在一排里，每一颗的下沿都点得到，点气泡下方空处点到的是后面的窗口；悬停「今晚」写出 20:00 ② 两条时点「逐条处理」→ 面板打开并直接逐条处理 ③ 任务行里点「→ Claude」→ 切到那个应用的窗口 ④ 到期弹层打字「周五 10:30」回车 → 设好；按 Esc 只关弹层，面板还在；中文输入法选字时回车不误设
72. 会议与账单：① 日历里建一条带会议链接的日程（链接写在备注里），开始前 10 分钟 → 今天页卡片、时间块、⌘K 都有「加入会议」，点了用默认浏览器打开 ② 目录里的订阅标记取消 → 气泡「去官网」打开对的网站；iCloud 点「管理订阅」→ 到 App Store 的订阅管理 ③ 消费分析「导出 CSV」→ 用 Numbers 和 Excel 打开中文不乱码
73. 截图取色与出图：① 在内建广色域屏上截一块纯色，放大镜的色值与「数码测色计」（选 sRGB）相差不超过 2；诊断日志有没有「色彩配置…已换算到 sRGB」都记下来 ② 存下来的图和原画面并排看，颜色一致
74. 截图发送：① 遮罩里按 ⌘⏎ → 截图结束，图贴进当前目标，「剪贴」里也有一条 ② 编辑窗（窗口置顶）点发送 → 目标应用收到图，编辑窗没有挡住粘贴 ③ 钉图右键「发到 …」→ 发完钉图还在原处 ④ 用 ⌘⏎ 写完一段标注文字时连按两下 → 不会发出去
75. 长截屏与钉图：① 长截屏放着不动 2 分钟 → 自动结束并说明原因；一直滚到上限 → 预览里先提醒，结束后说明后面的没截到 ② 菜单栏「收起全部钉图」→ 再截一次图、再秒切一次工作台，收起的都不会冒出来；「显示全部钉图」回到原位 ③ 双击关掉一张钉图 → 气泡点「撤销」，回到原来的位置、大小和透明度
76. 图内翻译与编辑窗：① 截一块全是中文的画面点翻译 → 变成英文；日文画面在没配 AI 时写「本机只能翻中英文」 ② 按住翻译按钮 → 图上临时显示原文，松开回到译文 ③ 编辑窗里触控板捏合放大、按住空格拖动 → 画面跟手，指针下的内容不漂
77. 融合里的现场：① 摆好几扇窗，点「退出融合」→ 气泡点「撤销」→ 窗口、并排、笔记和待发的内容都回来 ② 换到另一份组合 → 气泡点「退回」回到原来那份 ③ 开着融合时退出 Toskr，2 分钟内再打开 → 接着原来的融合；隔久了再开不接 ④ 拔掉外接屏后退出融合 → 写明几扇窗在等屏幕，接上后放回并说一声；这期间自己挪过的窗口不再动 ⑤ 打开一个里面有应用没在运行的现场 → 卡片写「正在打开 X…」，应用启动后摆好，最多等 10 秒
78. 外框与切换：① 开着台前调度，在融合里来回切应用十几次 → 没碰窗口时外框不淡出；诊断日志里搜「先等它回来」，看偏了多少、有没有回到原处 ② 让一扇窗进系统全屏，按「下一个应用」→ 跳过它、它仍在全屏；点左栏图标能叫回
79. 重新打开的窗口：① 融合里的 Cursor 关掉窗口（不退出）再新开一扇 → 气泡「Cursor 重新打开了」，点「放回融合」回到原来的格子 ② 退出 Cursor 再打开、一次开出两扇 → 同一条气泡，放回的是标题最像原来的那扇 ③ 不点气泡，从融合菜单「暂时不在的应用」里选「放回 Cursor」
80. 鼠标动作核对按钮名（Claude、Codex、浏览器各一次）：① 选位置时点在一个按钮上 → 目标卡写出按钮名和「（按钮）」，第二行是坐标 ② 不改动直接命中 → 照常点击 ③ 让那个位置换成别的按钮再命中 → 不点，命中卡写「位置上现在是「…」，没有点击」 ④ 点在没有名字的地方 → 写「没有按钮名，点击前只核对窗口」
81. 规则的提示：① 启用区域提醒后切到别的应用 → 气泡「已暂停监听 · 切回 X 继续」，只说一次 ② 断网后触发一条带手机推送的规则 → 气泡说没发出，点「设备设置」直接滚到那一行 ③ 记一下菜单栏录屏紫点亮多久
82. 消息监听断开：① 自动接入后退出 IM → 气泡「消息监听断开了」，点「重新接入」能接上 ② 断开着重启 Toskr → 约 4 秒后提醒一次，再重启不再提醒 ③ 粘贴脚本的方式关掉 IM → 90 秒后只有消息页变成断开，不弹气泡
83. 更新下载：① 点「下载并安装」→「后台下载」，标题栏胶囊写着百分比，再点回到弹窗 ② 下载中点「取消」→ 真的停下，能再次下载 ③ 开着标注窗等它下载完 → 不重启，气泡「重启后生效」，点「重启更新」才重启 ④ 断网点「检查更新」→ 写没连上，按钮变「重试」
84. 诊断：① 设置 › 诊断点「复制诊断信息」，粘到文本编辑里通读一遍：没有用户名、文件夹名、应用里的内容和网址 ② 点「报告问题」→ 先复制，再打开 GitHub 新建问题页（模板要推送后才有）
85. 备份位置失效：把自动备份指到外置盘后推出 → 立即备份一次，设置 › 数据写明原因和上次成功的时间；选新位置后马上备份
86. 教程和权限：没给辅助功能授权时开始教程 → 停在授权那步时顶部不再有第二条横幅；退出教程后横幅回来；输入监控那步点「重启 Toskr」能重启并接着走
87. 数据打不开（只用另外的包标识和数据目录试，别拿自己的数据试）：① 数据文件截掉一半 → 「数据文件坏了」，用恢复点打开后笔记还在，`old-data-…` 里有坏文件 ② 钥匙串授权点「拒绝」→「没读到数据密钥」，点「重试」会再弹系统授权 ③ 删掉钥匙串里的数据密钥 →「这台电脑的密钥不在了」，用带密码的备份能恢复；「重新开始」先再问一次 ④ 选备份的系统窗口出现在最前面，能选中文件
88. 换 AI 服务：配好一家后把地址换成另一家 → 密钥显示要重新填，原来的密钥没有发给新地址；换回去也要重填；本机地址不用密钥也能请求
89. 重复任务：改时间、拖时间轴只动这一期，下一期仍按原来的日子；完成后气泡写明下一期，「跳过这次」能撤销；漏了几期再完成，下一期直接到今天以后
90. 最近删除：删卡 → ☰ 整理 › 最近删除里能找到，恢复后回到原分组；彻底删除和清空都先问一次；7 天前的自动清掉
91. 不再提醒：预检里点命中的词 →「以后不再提醒这个值」→ 下次发同一个值不再提示，换一个值照常提示；设置 › 隐私保护里能删掉
92. 多张卡预检：上移、下移、去掉、加回来后，真正贴进目标应用的顺序和内容一致；三种拼法（编号、空行、分隔线）各发一次
93. 模板变量：带 {剪贴板}、{输入:…}、{选项:…} 的模板发一次，填的值进了目标应用；剪贴板里是密码管理器的内容时不带上；导入别人导出的模板文件
94. 化名多种叫法：词条加「其他叫法」后发送，几种叫法都换成同一个占位符；捕获回复后还原成「原文」那个叫法
95. 重新准备：在详情里只发选中的一段并套模板，让它发送失败 → 切到另一个应用，最近发送里点「重新准备」→ 预检里还是那一段、那个模板，写明「上次发往 X，这次是 Y」；点「换回 X」后真的贴到 X
96. 数据格式 40：用旧包打开升级后的数据会提示只读；**先退出旧包、备份一次再升级**
97. 同一应用的几扇窗口合成一格：融合里放两扇访达（或 Chrome）窗口和另一个应用。① 左栏访达只有一格，左下角小牌写「2」，按住 ⌘ 时换成编号 ② 停在图标上 → 列出两扇，点哪扇切到哪扇；把其中一扇最小化再看，仍在列表里 ③ 从别的应用点这一格 → 回到最近用过的那扇；连按它的 ⌘ 数字 → 在两扇之间轮换 ④ 右键 → 最上面是两扇的名字，「收成小窗」「移除」里可以只选一扇 ⑤ 正在用访达时把这一格拖到舞台 → 两扇访达横排 ⑥ 拖出外框 → 提示「移除 2 扇」，松手两扇都回原位，点「撤销」一次全部回来 ⑦ 右键 › 窗口分类 改整格的分类；两扇分类不同时各占一格 ⑧ 其中一扇的 Claude 等你确认时，从别的窗口点这一格（或按它的 ⌘ 数字）→ 直接到那扇，不去最近用过的那扇 ⑨ 三扇时停在图标上，从列表里拖一行出来 → 小图跟着指针、列表收起，左右两半都能放，松手后就是那扇去横排；拖到左栏松手、按 Esc 都不动 ⑩ 指针停在列表里已融合的一行 → 右侧出「收成小窗」「从融合移除」，点了只动那一扇，点行的其他地方仍是切过去；融合外的行没有这两个按钮 ⑪ 同一应用还有一扇在融合外时，从列表把它拖到舞台 → 加入并横排；点「撤销」回到原位、退出融合；摆不下时提示并放回原位，不留在融合里 ⑫ 没有等你确认的、有一扇刚做完还没看时，从别的窗口点这一格 → 到做完的那扇

98. 横排那一格的右键菜单：左右并排两个应用 → 右键左栏叠放图标 →「收成小窗 X」逐扇给，点一项那扇收成小窗、横排散掉、另一扇留在融合里；切到别的窗口让横排收成一页后再试一次，一样；页里有笔记时没有「收成小窗 笔记」，仍有「移除」；「设为私密窗口 X」逐个应用给，设过的写「取消私密窗口 X」，「窗口分类」整格一起换。
99. 多块屏时右键菜单的位置：把融合放到左边紧挨另一块屏的那块屏上，点左栏图标的最左侧弹右键菜单，连试十次 → 菜单都出在图标旁，不跑到右侧侧脊那边；面板停在与另一块屏相接的右缘时，卡片右键同样出在指针旁。
100. 小窗回到融合：① 融合里收走单独一扇 → 小窗按钮写「回融合」；点它、双击画面、按快捷键、⌘Tab 切到那个应用，各试一次 → 都回到左栏原来那一格、在舞台上、拿到键盘 ② 左右横排、比例拖成约 6:4，收走一扇再回来 → 左右位置和比例照旧；三扇横排收走中间一扇再回来也一样 ③ 收走后把另一扇移出融合、或拿去和别的窗口横排，再点「回融合」→ 只回自己那一格，别的横排不散 ④ 点 ✕ → 气泡写「窗口回到融合」，正在打字的窗口不丢键盘、当前窗口不变；另一扇就是当前窗口时当场拼回横排 ⑤ 小窗右键：「放到融合外」、半屏、全屏、「弹出为独立窗口」→ 都离开融合 ⑥ 收着时退出融合 → 按钮变回「主窗口」，回到进融合前的位置 ⑦ 把外框拖小、挪开一点，融合里只留一扇再收走 → 融合关掉，小窗仍写「回融合」；点它 → 融合在原来的位置、原来的大小重新打开，没有色块从别处飞来；再收走一次点 ✕ → 只回进融合前的位置，融合不打开；收着时另开一份融合 → 按钮变回「主窗口」
101. 横排格的悬停列表：左右横排两个应用，指针停在左栏叠放图标上约 0.3 秒 → 列出两扇，按左右顺序，右上角写比例；点一行换到那一扇、横排不散；切到别的窗口让横排收成一页，再点一行 → 整页恢复、那一扇在用；右键分隔线「单独看」后表头写「返回横排」；停在行上点「收成小窗」「从融合移除」只动那一扇；菜单栏不常亮紫点
102. 快速设为 / 取消私密：① 按住 ⌥ 点左栏图标 → 气泡「已设为私密…」，不切过去、不隐藏正在用的应用；再 ⌥ 点一次 → 「已取消私密…」；点气泡上的「撤销」→ 回到上一步 ② 悬停列表里停在一行上 → 最左边的眼睛按钮，横排格和多窗口合成的格点了列表不关、图标在「眼睛划掉 / 眼睛」之间换（只有一扇在融合里的应用设为私密后列表会收起，单个私密窗口本来就不出列表） ③ 左栏右键最上面几项里有「设为 / 取消私密窗口」，横排格逐个应用列出 ④ 面板里 ⌘K 输「私密」→ 「设为 / 取消私密窗口 〈前面的应用〉」 ⑤ 小窗上：鼠标移上去，✕ 左边的眼睛按钮（右键菜单里同一项）→ 设了画面不马上盖，鼠标走开 3 秒后盖住；再停上去揭开，点一次取消 → 走开也不盖；点按钮时正在打字的窗口不丢键盘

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
- 复制文件：图片各成一张卡，其余收成路径；空选区不收整行，选中图片收成图片卡 — `TestCopiedFilesBecomeImagesOrPaths` `TestClipWatcherPrefersFiles` `TestFilePathResolvesReferenceURL` `TestCaptureEmptySelectionAndImage` `TestTriggerCapturesSelectedImage`
- 隐身模式：非 warn 气泡静默，warn 照常显示 — `TestStealthSilencesNonWarn`

列表与面板

- 删除、合并、清理已完成可撤销并回到原位；已完成沉底折叠 — `TestDeleteWithUndo` `TestDeleteRestoreKeepsPosition` `TestCmdClickMultiSelectThenMergeWithUndo` `TestDoneFoldAndClearWithUndo`
- ⌘F 搜索命中计数、高亮、关闭清空；过滤词 — `TestSearchCountAndHighlight` `TestSearchFilters`
- 搜索时命中的分组直接列出笔记（含已完成），不改存下的折叠状态；拖动分组坞里名字写全 — `TestSearchUnfoldsGroups` `TestSearchUnfoldNoBlank` `TestSearchManyDoneStaysFolded` `TestNoteDockFullNames`
- 按文件夹名搜索列出整组；⌘K 打开文件夹（展开、组头到顶、收件箱走抽屉）；窄面板分组坞一页 3 格 — `TestSearchByGroupName` `TestCommandOpensGroup` `TestCommandOpensInboxDrawer` `TestDockPerPage`
- 键盘拖拽排序（Space 拾起、↑↓ 跨组、Esc 回原位）、卡片右键与快捷键 — `TestKeyboardDragReorder` `TestCardMenuAndKeys`
- 拖拽排序、拖进分组、悬停折叠组自动展开 — `TestDragReorderNotesAndTasks` `TestDragHoverExpandsCollapsedGroup`
- 页签拖动重排、⌘←→ / ⌃Tab 切换、双击页签焦点回到第一张 — `TestTabsOrderDragAndDoubleClick`
- ⌘K 命令面板；底部快捷键提示随状态变化 — `TestCommandPalette` `TestKeyHintsFollowState`
- ⌘K 的命令名跟着页签，别名和拼音能搜到；最近用过的排最前；暂停时长在二级里选 — `TestCommandAliases` `TestCommandRecentAndPause`
- ☰ 菜单开着时键盘归菜单；⌘P 说明会不会收起；换页、搜索、打开详情时放下拾起的卡 — `TestPanelMenuKeys` `TestPinToggleSays` `TestLiftedCardDropsOnLeave`
- 长按 ⌥ 的速查只列这一页的键，各种大小都放得下，融合开着时多一组 — `TestShortcutSheetGroups` `TestShortcutSheetFits`
- 勾选时输入框收起、有草稿或正在写时不收；清除选择在最左 — `TestComposerYieldsToSelection` `TestNewNoteHotkeyShowsComposer`
- 横幅一个主按钮；气泡的「撤销」一直看得见；增强对比度；按钮和页签有名字 — `TestBannerShots` `TestHUDUndoAlwaysShown` `TestHighContrast` `TestPanelButtonsNamed`
- 托盘写恢复时刻、列逾期任务 — `TestTrayPauseAndOverdue`
- 没勾选时 ⌘⏎ / ⌘C 处理键盘选中的那条；列表跟着键盘滚；折叠的分段不参与键盘；图片墙 ↑↓ 换排；笔记页组头能停、→ ← 开合、⌥⌘← → 换组 — `TestCmdEnterSendsKeyboardPick` `TestKeyboardPickNeverStale` `TestFocusNoteOpensFoldedBand` `TestClipListFollowsKeyboard` `TestFoldedClipBandSkipped` `TestClipWallMovesByRow` `TestNoteGroupsByKeyboard`
- 勾选几张就作用几张，没显示的张数写在条上；右键编辑打开的是那一张；已完成的内容再收一次放回组顶；⌘K 里鼠标不动时不抢键盘选中 — `TestChosenActsOnAllCounted` `TestClipChosenSurvivesFilter` `TestRightClickEditOpensThatCard` `TestDuplicateOfDoneComesBack` `TestPaletteStillMouseKeepsKeyboardChoice`
- 模糊的卡在列表、方块、逐条整理、气泡、拖动小卡里都不露正文；紧凑列表密钥打码并写剩余时间 — `TestBlurredNoteNeverShowsBody` `TestBlurredGroupCaptureHidden` `TestClipCompactMasksAndCountsDown`
- Platinum 配色下各种横幅、更新按钮、回车确认、回复检查都出现 — `TestPlatinumShowsWhatDefaultShows`
- 卡片右键菜单分区、自定义开关与排序 — `TestCardMenuConfig` `TestCardMenuSettings`
- 输入框草稿与所选分组跨重启保留 — `TestDraftPersistsAcrossRestart`

投递

- 粘贴后 1.5s 还原剪贴板、目标不在前台就中止、每段前核对前台、焦点漂走不回车、目标到前台后等 180ms 再粘 — `TestDeliverPastesAndRestores` `TestDeliverAbortsWhenTargetNotFront` `TestDeliverStopsOnFocusDrift` `TestDeliverSettlesBeforePaste` `TestPropDeliverKeysOnlyReachTarget`
- 发送期间用户复制了新内容：不还原并给 info 气泡 — `TestDeliverDoesNotClobberUserCopyDuringRestoreWindow` `TestPropClipRestoreSkipTold`
- 发送失败唤回面板、目标不变 — `TestPropFailedSendRevealsPanel`
- 连点 / 连按只投递一次 — `TestPropDeliverOnceWhileInFlight` `TestQuickDoubleClickSendsOnce`
- 没核实到贴上的不标完成、留在「需处理」，确认后标完成 — `TestFinishDeliverUnverifiedStaysOpen`
- 撤销保留 10 步、到期自动作废；到期气泡排队、截图后放回，不处理就一直在；点气泡定位到任务 / 账单那一行；错过的账单提醒补一次 — `TestUndoKeepsSeveralSteps` `TestUndoStepsExpireAndCap` `TestDueToastStaysUntilHandled` `TestFocusTaskShowsRow` `TestFocusBillShowsRow` `TestBillReminderCatchesUp`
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
- 随图发送的备注也过隐私检查；遮挡框按字的位置画 — `TestImageNoteCheckedBeforeSend` `TestOCRRuneBoxesCoverText`
- 可逆化名：词典、发送前替换、预检逐项还原、命中加入词典、选词加入词典 — `TestAliasDictionaryFlow` `TestPreflightAliasRevert` `TestPreflightFindingToDictionary` `TestSelBarAddAlias`
- 回复卡恢复占位符（凭据类不还原） — `TestRestoreReplyPlaceholders`
- 发送方案匹配、终端命中「终端（安全）」、快速切换临时方案与绑定、粘贴规则页 — `TestResolveProfile` `TestSendProfilesQuickSwitchAndPolicies` `TestPasteRulesInspector`

AI、最近发送与统计

- AI 设置（预设、模型列表、测试连接、删除密钥）、AI 请求隐私闸、拒绝缺密钥与明文 HTTP — `TestAISettings` `TestAIAuthorizeGate` `TestRewriteRejectsMissingKeyAndPlainHTTP`
- 速记 ✨ 建任务、失败按原文建；拆子任务 — `TestTaskQuickAddAI` `TestSplitSubtasks`
- 长文交给 AI 改写时保留超出上限的后半段 — `TestLongCardAIReviewKeepsTail` `TestLongSelectionAIKeepsTail`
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
- 备份密码：本机不问、换一把密钥凭密码打开、输错报错；换数据目录和整库换密钥时跟着走，密码文件坏了导出报错；整份恢复可带回模板、化名、共享密钥和规则，本机已有的保留 — `TestBackupPasswordOpensElsewhere` `TestBackupPasswordFollowsData` `TestReplaceFromBackupOwnContent` `TestBackupPasswordSheet` `TestBackupRestoreOnAnotherMac`
- 恢复点引用的图片不被回收，恢复后图片都在 — `TestRecoveryPointKeepsItsImages`
- 正式版接续旧版数据与旧版自定义目录 — `TestAdoptLegacyData` `TestInheritLegacyDataDir`

详情窗

- Markdown 正文：粗斜体、删除线、行内代码、链接、引用、任务框、多级列表、表格；划词换算回原文 — `TestParseInline` `TestDetailMarkdown` `TestMapMDSelection` `TestDetailCodeFollowsFontSize`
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
- 信用卡逾期一直显示、每天提醒一次；筛选开着时能改任务标题、键盘和勾选只算显示的 — `TestOverdueCardStaysVisible` `TestOverdueCardRemindsDaily` `TestTaskFilterOpenLetsTitleType` `TestTaskFilterKeysAndChosenFollowVisible`
- 「今天」日程排序；提醒事项三方合并、冲突以 Toskr 为准、导入不重复 — `TestTodayCalendarEvents` `TestPlanRemindersThreeWay` `TestReminderSyncRoundTrip`

截图

- 选区拖动 / 缩放 / 微调、标注撤销与选中调整、出图像素与圆角阴影、取色复制 — `TestShotDragResizeAndNudge` `TestShotDrawUndoAndEditShape` `TestShotExportPixelsAndFrame` `TestShotLoupeAndCopyColor`
- 文字与批注编号、批注说明写进卡片备注；⏎ 换行、⌘⏎ / Esc / 完成钮收尾，文字末尾空行不留，多行说明续行缩进 — `TestShotTextAndCallout` `TestShotTextTrailingNewlineTrimmed` `TestCalloutNumbering` `TestCalloutPrompt` `TestCalloutNumbersAndPromptInClip`
- 存入「剪贴」/ 存入分组 — `TestShotSaveStoresClipWithCaption` `TestShotSectionButton`
- ⌥⏎ / ⌥ 双击 / 工具条「在编辑窗中打开」转标注窗（不先入库、标注带过去可再编辑、不重复加圆角阴影，标注窗 ✓ 才存入「剪贴」）；普通双击仍直接存入 — `TestShotAltEnterOpensEditor` `TestShotAltDoubleClickOpensEditor` `TestShotEditButtonOpensEditor`
- 标注窗没出图就关（Esc / ✕ / 标题栏）：未存的截图或有标注时气泡可撤销、原样重开；截图前面板开着时存入或关窗后恢复面板 — `TestShotEditorEscUndoAndRestorePanel` `TestLongEditorEscUndoOnlyWhenSomethingLost` `TestLongEditorDiscardVisibleInStealth`（隐身下改走 warn 照样可见）
- 另存为取消或失败时截图可找回；记住上次的文件夹 — `TestShotSaveAsCancelCanRestore` `TestLongEditorSaveAsFailureAndLastFolder`
- 批注说明跟着图走（存入、替换、钉图、另存为）；长图分段识别并显示进度，没读到文字时不说已打码 — `TestWithCallouts` `TestCalloutsFollowEveryOutput` `TestOCRSegmentsAndMerge` `TestOCRTallImage` `TestLongOCRProgressAndEmptyScan`
- 长截屏拼接（连续、吸顶 / 吸底只留一次、往回滚不重复、快滚不漏） — `TestPlainPageStitchesContiguously` `TestStickyHeaderAndFooterKeptOnce` `TestManualScrollBackDoesNotDuplicate` `TestFastScrollOnSparsePageNeitherDuplicatesNorSkips`
- 钉图缩放、标注写回钉图、标注窗裁剪保存 — `TestPinWheelZoom` `TestLongEditorWritesBackToPin` `TestLongEditorDrawCropAndSave`
- 图内翻译先走本机、缺语言包时的提示与改用 AI；本机翻译状态行 — `TestTranslateTextsLocalFirstThenFallback` `TestLocalTranslateStatusRow`
- 区域截图总开关、截图时隐藏 Toskr、「截图」子页签 — `TestScreenshotEnableAndHideSelf` `TestCaptureScreenshotSubpage`

小窗

- 收起、停到屏幕角外、键盘交给下一扇；主窗口 / 全屏 / 半屏 / 弹出 / ✕ 与撤销 / 换一个窗口；应用有最小宽度、不肯挪、没答复；取不到画面时不动窗口 — `TestMiniShrinkAndRestore` `TestMiniPlacements` `TestMiniPopOut` `TestMiniAppKeepsMinWidth` `TestMiniDismissAndUndo` `TestMiniSwitchWindow` `TestMiniDoesNotOpen` `TestMiniAppWontPark` `TestMiniSwitchWhenAppBusy` `TestMiniFromFullScreen`
- 位置、大小、在哪块屏幕：拖到任意位置、吸附、重启后恢复、屏幕没接着时的去处、偏好文件写坏 — `TestMiniRemembersPosition` `TestMiniRemembersSize` `TestMiniRemembersScreen` `TestMiniPrefsFile` `TestMiniDockSpots` `TestMiniOwnPosition` `TestMiniClear` `TestMiniParkCorner`
- 真窗口关了、藏了、被挪走、换大小、切到它（上面压着系统的取画面小控件时也算）；停流后重取；和融合互相进出；崩溃、退出后放回；老板键与截图时藏起；私密应用蒙着；自己取画面不算有人在看屏幕 — `TestMiniWatchesWindow` `TestMiniFollowsSwitchToWindow` `TestMiniUnderCaptureBadge` `TestMiniStreamStops` `TestMiniAndFusion` `TestMiniLastFusedWindow` `TestMiniYieldsToFullFusion` `TestMiniGivesWindowBack` `TestMiniHold` `TestMiniPrivateApp` `TestMiniIsNotAWatcher`
- 切桌面、最小化的动画和锁屏时报的假位置不算数；系统自己挪的（隐藏后显示、解锁、程序坞变高）重新停过去，不和它一直争 — `TestMiniIgnoresAnimatedBounds` `TestMiniSystemMovesWindow` `TestMiniMovedWhileAsking` `TestMiniGivesUpParking` `TestMiniShows`
- 悬停出按钮、每个按钮与菜单、窄小窗少放按钮、拖动与缩放、双击、各入口 — `TestMiniViewButtons` `TestMiniViewStep` `TestMiniViewNarrow` `TestMiniMenu` `TestMiniViewDrag` `TestMiniViewDoubleClick` `TestMiniViewCovers` `TestMiniEntrances`

剪贴与笔记（12-23 清单第 4 批）

- 搜索分词、整句、过滤词、来源候选、没结果时的建议、命中片段与打开后的查找 — `TestSearchWordsApart` `TestSearchDayAndKind` `TestSearchAppHints` `TestSearchSuggest` `TestSearchShowsPassage`
- 删分组可撤销、只清当前组、多选菜单、紧凑行内改名；标签改名、合并、移除 — `TestDeleteSectionUndo` `TestSectionClearDoneKeepsTarget` `TestMultiSelectMenuActs` `TestCompactInlineEdit` `TestTagManage`
- 剪贴空状态、置顶收起、复制不再收一次、自动置顶提示、图片墙底行、单独设置的保留时长、紧凑行操作钮；单独写的域名认不认链接 — `TestClipEmptyStates` `TestClipPinsFold` `TestClipCopyOwnAndAutoPin` `TestClipIgnoresQueueKeys` `TestClipTileLine` `TestClipRetentionExceptions` `TestClipCompactActs` `TestDetect`
- 逐条整理的进度、上一条、图片与长文、第 10 个以后的分组 — `TestInboxTriageKeys` `TestInboxTriageBackAndProgress` `TestInboxTriageManyGroups`
- 离开详情时的保存与撤销、静默保存、↑↓ 换卡；AI 断流、超时、连不上 — `TestDetailLeaveUndo` `TestDetailArrowsSwitch` `TestAIReviewCut` `TestRewriteStreamBroken`
- 「处理」菜单分组、主按钮 — `TestTextOpGroups` `TestDockPrimary`

发送与任务（12-23 清单第 5 批）

- 发送：手动选的目标、被拦后接着发、预检预览标出命中、全部替换并发送、改过的正文留一份、失败重试与补发、最近发送分组与搜索、代码外框、内置模板进常用、还原化名 — `TestPreflightReplaceAllAndSend` `TestPreflightPreviewMarks` `TestPreflightKeepsEdits` `TestPreflightRescanAppliesAliases` `TestDrawerOlderAndSearch`，另有 `send_polish_test.go` `delivery_retry_test.go`
- 今天页：一行统计、下一个卡片、往日先露两条、全天小片；加入会议的时段与地址识别；今天页、订阅页的键盘和子页切换 — `TestTodayCompact` `TestRDTodayNextAndStats` `TestJoinMeeting` `TestMeetingURL` `TestTodayAndBillKeys`
- 到期弹层直接写时间、三段摘要；到期气泡一排按钮都在能点的高度里、逐条处理 — `TestDuePopoverTyping` `TestTaskDuePopover` `TestDueHUDButtonsOneRow` `TestDueReminderHUD`
- 任务行的操作与去向、速记里的「每周一三五」、逐条处理六格 — `TestParseQuickWeekdays`，另有 `tasks_row_test.go`
- 账单：改备注不动还款日、恢复不补记、补填开始日期；往期改、删、补与撤销；CSV；取消后的官网入口 — `TestBillEditKeepsLedger` `TestBillHistoryEditAndCSV` `TestCancelBillOffersSite`

截图（12-23 清单第 6 批）

- 数字键选工具、方向键挪标注、⌘⏎ 发送（写完文字时多按的一下不算）、清掉的标注 ⌘Z 找回 — `TestShotNumberAndArrowKeys` `TestShotCmdEnterSends` `TestShotTextAndCallout` `TestShotClearedRestore`
- 工具条选工具前后位置不变、放不下时进选区内侧底部；结果写在选区旁；聚光灯框内像素不变；放大镜两行色值 — `TestShotToolbarStaysPut` `TestShotFrameBarTop` `TestShotSayPlace` `TestShotSpotlightKeepsPixels` `TestShotLoupeTwoLines`
- 带 Display P3 配置的截图换算到 sRGB — `TestScreenshotColorProfile`
- 翻译换方向、非中英文的说明、三格切换、按住看原文、取消后再点不重新请求；识别面板的空结果与二维码 — `TestTranslateDirections` `TestShotTranslateSwitchAndPeek` `TestShotOCREmptyAndQR`
- 编辑窗缩放、平移、按键，复查打码时不能改；长截屏停止原因；钉图收起与撤销关闭；设置页跳到快捷键 — `TestLongEditorZoomAndPan` `TestLongEditorKeysAndVerifying` `TestLongStopAndLeftNotes` `TestPinStowAndUndoClose` `TestShotSettingsKeyJump`

融合（12-23 清单第 7 批）

- 退出、分出最后一扇、换组合都能整份撤销；重启 2 分钟内接着；没放回的窗口写明在等什么；现场会启动没开着的应用 — `TestFuseExitUndoWhole` `TestFuseLastDetachUndoOutbox` `TestFuseSwitchBack` `TestFuseResume` `TestFuseWaitDesktopNote` `TestSceneLaunches`
- 切走时说一声、动作没做成的气泡、推送失败、试跑采用顺序、规则行的说明、失败卡主按钮 — `TestFuseToldWhenLeaving` `TestFuseActionFailHUD` `TestBarkPushFailHUD` `TestFuseGroupTrialAdopt` `TestFuseRuleRowWhy` `TestFuseFailedCard` `TestFuseFailedCardOnce` `TestFuseActionSummary`
- 旧默认组合并进列表一次、设为默认 / 取消；组合有改动时更新、还原，都能撤销 — `TestFuseDefaultMerged` `TestFuseSetChanged` `TestFuseSameWindows`
- 窗口自己偏开又回来时外框不动、真挪走才淡出；下一个应用跳过全屏和别的桌面 — `TestFuseDriftBack` `TestFuseAppMovesWindow` `TestFuseStepSkipsAway`
- 关了又开、重启开几扇时放回原来的位置；点击前核对按钮名 — `TestFuseReopened` `TestFuseRestartPicksByTitle` `TestFusePointerName`
- 侧脊笔记格两行标题、发送结果、暂存角标；跳到融合设置时滚到那一行 — `TestFuseSpineNoteFaces` `TestFuseSettingsJumpToRow`

消息、秘文与设置（12-23 清单第 8 批）
- 监听断开的提示、重启后提醒一次、脚本方式只改页面、接入方式两张卡 — `TestIMDropped` `TestIMDroppedWhileStarting` `TestIMScriptQuiet` `TestMessageNote` `TestMessagePageState` `TestIMWayCards`
- 消息转任务可撤销，恢复待处理不删任务 — `TestMessageTaskUndo`
- 秘文密钥表单和菜单、触发键说明 — `TestSecretKeyForm` `TestSecretKeyMenu` `TestTriggerKeyWording`
- 设置搜索能找到页和分组，没配 AI 的提示带入口，没有过期的设置路径 — `TestSettingsSearchFindsPages` `TestAIMissingHints` `TestNoStaleSettingsPath`
- 检查更新的结果和时间、连不上 7 天出小点 — `TestUpdateCheckResultShown`
- 后台下载、取消、有没存的内容时不重启 — `TestDownloadInBackgroundAndCancel` `TestInstallWaitsForUnsavedWork`
- 备份状态行 — `TestBackupStatusRow`
- 诊断信息脱敏、今天失败次数、上次崩溃 — `TestDiagReportHidesNames` `TestShareHidesNames` `TestFailedTodayAndLastCrash`
- 右键菜单设置的预览、拖动、分区恢复默认 — `TestMenuPreviewMatchesMenu` `TestMenuSettingsDragResetPreview`
- 恢复点和现在的差别、恢复前确认 — `TestRecoveryPointDetail`
- 教程停在授权那步时不出横幅 — `TestCoachOwnsPermissionPrompt` `TestRehearsalPauseSkip`
- 数据打不开的三种出路，旧文件保留，中途失败退回原样 — `TestRescueDamagedFile` `TestRescueKeyRefused` `TestRescueKeyMissing` `TestRescueFromPoint` `TestRescueFromBackupNewKey` `TestRescueEmptyAndRollback`

下班倒计时
- 上午倒数到午饭、过后倒数到晚上；午饭只出气泡，正忙时等忙完，晚过半小时作废，不耽误晚上那次；中午的时间不在上下班之间就不算 — `TestOffworkLunch` `TestOffworkLunchDue` `TestOffworkLunchCell` `TestOffworkSettings`

数据格式 39（12-23 清单第 9 批）
- AI 密钥只发给填它时的那家，升级时记到当前地址名下 — `TestAIKeyStaysWithItsHost` `TestAIKeyHostUpgrade` `TestAISettings`
- 剪贴视图、今天页默认时间、月历周视图记住选择 — `TestClipViewButtonFollowsScroll` `TestTodayDefaultHour` `TestTaskWeekView`
- 重复任务只改这一期、跳过、下一期气泡 — `TestPostponeKeepsSeries` `TestNextSkipsPastOccurrences` `TestRecurringTaskBubbles`
- 最近删除的保存、恢复、到期清理 — `TestTrash` `TestRecentlyDeleted`
- 不再提醒的值、内网地址 — `TestAllowValueFromPreflight` `TestLocalAndLANAddresses`
- 预检里调顺序、去掉卡片、拼法，队列从上到下发 — `TestPreflightCards` `TestSendQueueTopDown`
- 模板变量、填空、插入和导入 — `TestTemplateFields` `TestTemplateInsertAndImport`
- 化名多种叫法、不分大小写、预检带上下文 — `TestAliasNamesMatch` `TestAliasEditNames` `TestPreflightAliasContext`
- 发送记录的来源、模板、格式，重新准备和换回目标 — `TestResendKeepsWhatWasSent` `TestDrawerSourceKinds`
- 字段变了必须升版本号 — `TestSchemaFingerprint`
- 由更新版本写入的横幅能检查更新 — `TestNewerBannerChecksUpdate`

融合规则与应用状态

- 切走时停掉还在等的一次性规则并提示、能切回启用，已有结果的留着；应用状态收到第一次上报才算接入 — `TestFuseLeaveOneShotRules` `TestFuseReturnWaitsForWindow` `TestAgentHeard` `TestAgentHookSettings`

设置、权限与更新

- 权限页只列已开启功能需要的权限、权限横幅判定 — `TestFeatureSwitchesAndPermissions` `TestPermissionBanner`
- 快捷键页只放按键录制、冲突拒绝；清掉的截图快捷键重启后仍是空的；「高级」折叠且可搜索 — `TestShortcutsPageOnlyKeys` `TestClearedScreenshotKeyStaysCleared` `TestHotkeyRecorderAndCaptureSettings` `TestSettingsAdvancedFold`
- 更新弹窗时间线、跳过此版本、更新后「新版本内容」只提醒一次、静默检查 — `TestUpdateDialogTimeline` `TestSkipUpdate` `TestWhatsNewAfterUpdate` `TestSilentUpdateNotifiesOnce` `TestAboutRowsManualInstallAndLinks`
- 软件更新五个选项的默认值、存取与连带关系，检查间隔，下载失败后再试与次数上限，下载好后重启，有事在做时不自动重启，封存着现场时重启后应用接着藏、融合不自己打开 — `TestUpdateSettings` `TestUpdateDue` `TestDownloadedUpdateRestarts` `TestAutoDownloadFailure` `TestAutoRestart` `TestTakeIdleRestart` `TestIdleRestartKeepsScene` `TestIdleRestartLostCards` `TestIdleRestartLedgerUnwritable` `TestIdleRestartKeepsFusionClosed`
- 侧脊单页卡片：各格开合换页、点外面 / Esc / 再点一次收起、钉住、换成完整面板、单击选中、每页记高度与双击复位、放不下时退回完整面板、浮层范围与接鼠标区域、拖文字入库（手势本身要手测） — `TestPageCardCells` `TestPageCardClose` `TestPageCardToFull` `TestPageCardConfirmToFull` `TestPageCardNoGhost` `TestPageCardRowClick` `TestPageCardHeight` `TestPageCardFallback` `TestPageCardBox` `TestPageCardOverlayRegion` `TestSpineDropText`
- 屏缘停 0.2 秒才唤回、外侧有别的屏时不贴边 — `TestEdgeDwellAndSeam`
- 贴边 / 失焦规则（快捷键唤出保护、保持展开不入坞、拖动中失焦不收）与伴随停靠位计算 — `TestShortcutHoldBlocksEdgeHide` `TestPinnedFreeMoveNoEdgeHide` `TestBlurDuringDragDefersHide` `TestCompanionFollowsFrame` `TestCompanionSwitch`
- 横排那一格的右键菜单：当前并排和收起的页都能逐扇收成小窗、笔记除外、同名的带标题、整页换分类、私密按应用记；弹出菜单从两屏相接的边让开的距离（系统摆放本身要手测） — `TestFusePageMini` `TestFusePageMenu` `TestMenuSeamShift`
- 小窗回到融合：单扇、两扇、三扇按原位置和比例回去；同伴走了或去了别的横排、融合放满、应用没答复；✕ 和换一个窗口不换当前窗口、能撤销；按钮和菜单文案 — `TestMiniBackToFusion` `TestMiniBackToFusionBusy` `TestMiniBackToSplit` `TestMiniBackToThree` `TestMiniBackAlone` `TestMiniDismissToFusion` `TestMiniSwitchFromSplit` `TestMiniNoSeatLeft` `TestFusePageListMini`
- 收走最后一扇后「回融合」重新打开：外框、分类、组合名、暂时不在的成员照旧；应用没答复能再试；✕ 不打开；另开过一份不顶掉 — `TestMiniLastFusedWindow`
- 横排格的悬停列表：左右顺序与比例、点一行切换 / 恢复整页、逐扇收成小窗和移除、单独看、笔记、私密 — `TestFusePageList` `TestFusePageListMini` `TestFusePageListKinds`
- 快速设为 / 取消私密：右键、⌥ 点图标、悬停列表按钮、小窗按钮和菜单、⌘K，提示与撤销，总开关关着时不出 — `TestShadeMark` `TestShadeQuick` `TestFusePageListKinds` `TestMiniViewPrivate`

## 签名与授权备注

打包用钥匙串里的自签证书「Toskr Dev Signing」（`native/mygo.json` 的 `macos.signingIdentity`），同一证书重新编译不用重新授权辅助功能 / 输入监控。换机器时先在钥匙串建同名代码签名证书并信任，否则需在系统设置里删掉旧条目重新授权。
