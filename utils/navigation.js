const make=(name,entries)=>({name,links:entries.map(([label,to,sub])=>({label,to,...(sub?{items:sub.map(([label,to])=>({item:{label,to}}))}:{})}))})
export const sections={
  stuff:make('研究人员',[['师资力量','/stuff/teachers'],['学生培养','/stuff/understudents'],['桃李天下','/stuff/graduatestudents']]),
  research:make('科学研究',[['研究方向','/research/directions'],['科研成果','/research/results/output',[
    ['科研成果','/research/results/output'],['科研论文','/research/results/paper'],['专利 / 软著','/research/results/patent'],['科技奖励','/research/results/award']]],
    ['科研项目','/research/projects'],['科研支撑','/research/situations']]),
  cultivate:make('人才培养',[['课程建设','/cultivate/course'],['教学改革','/cultivate/teach'],['学科竞赛','/cultivate/competitions'],['教学奖励','/cultivate/awards'],['团队建设','/cultivate/team']]),
  resources:make('资源共享',[['数据集','/resources/database'],['代码集','/resources/codes']])
}
