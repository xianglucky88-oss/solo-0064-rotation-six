export const fields = [{
  key: 'seed',
  label: '比赛种子',
  min: 1,
  max: 99999999
}, {
  key: 'target',
  label: '目标分',
  min: 5,
  max: 25
}, {
  key: 'opponent',
  label: '客队打法',
  options: [['classic', '经典循环（原有自动打法）'], ['scout', '观察适应（读本场实际球路）']]
}];
