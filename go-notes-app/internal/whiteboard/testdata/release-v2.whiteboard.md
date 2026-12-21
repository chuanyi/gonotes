<!-- whiteboard:2 -->
# 发布流程白板

这份示例用于验证源码编辑、对象拖动和连线绑定。

## page @release 主流程

### box @review
- at: 0,0
- size: 240,124
- color: blue
- fill: semi

> 提交评审
> 检查发布清单

### box @deploy
- at: 400,0
- size: 220,124
- color: green
- fill: semi

> 发布上线

### edge @approval
- from: @review.e
- to: @deploy.w

> 评审通过

## page @retro 复盘

### note @retro-note
- at: 40,40

> 记录一次可以改进的地方。
