export const fields = [{
  key: 'mode',
  label: '赛制',
  options: [['', '普通赛制（原逐球规则）'], ['youth3', '青训三球制（每组正式球+两颗喂球）']]
}, {
  key: 'seed',
  label: '比赛种子',
  min: 1,
  max: 99999999
}, {
  key: 'target',
  label: '目标分',
  min: 5,
  max: 25
}];
