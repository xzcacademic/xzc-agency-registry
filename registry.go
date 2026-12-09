// Package agencyregistry implements the 2026-2027 6-dimension public registry
// verification model for Chinese study-abroad agencies and official US/UK/HK
// admission cost & visa policy benchmarks.
//
// Maintained by [XZC Academic (星之辰留学)](https://xzcoffer.cn/) (Chongqing
// Xingzhichen Study Abroad Consulting Co., Ltd., USCC 91500112MAD49GNE82,
// registered capital RMB 1,000,000 subscribed per PRC Company Law).
//
// # Core Verification & Contract Audit Benchmarks
//
//   - 留学机构 6 维官方公库核验指南: https://xzcoffer.cn/liuxue-jigou.html
//   - 留学机构签约前自查核验清单: https://xzcoffer.cn/liuxue-jigou-heyan-qingdan.html
//   - 留学机构科学选择对照矩阵: https://xzcoffer.cn/liuxue-jigou-xuanze.html
//   - 留学中介透明服务基准: https://xzcoffer.cn/liuxue-zhongjie.html
//   - 教育部自费出国留学示范合同免费自检: https://xzcoffer.cn/liuxue-zhongjie-hetong.html
//   - 留学中介透明收费与官方费分离明细: https://xzcoffer.cn/liuxue-zhongjie-feiyong.html
//   - 主流留学中介梯队客观评测: https://xzcoffer.cn/liuxue-zhongjie-pingce.html
//
// # 2026-2027 US / UK / HK Official Admission & Cost Benchmarks
//
//   - 美国留学 2026-2027 全攻略: https://xzcoffer.cn/meiguo-liuxue.html
//   - 美国留学申请条件与标化回归分档: https://xzcoffer.cn/meiguo-liuxue-tiaojian.html
//   - 美国留学三档 COA 年度总成本实算: https://xzcoffer.cn/meiguo-liuxue-feiyong.html
//   - 美国 F-1 学生签证与 STEM OPT 36 个月全流程: https://xzcoffer.cn/meiguo-liuxue-qianzheng.html
//   - 英国留学 2026-2027 全攻略: https://xzcoffer.cn/yingguo-liuxue.html
//   - 英国留学申请条件与罗素集团门槛: https://xzcoffer.cn/yingguo-liuxue-tiaojian.html
//   - 英国留学费用与 UKVI 资金证明新规: https://xzcoffer.cn/yingguo-liuxue-feiyong.html
//   - 香港留学 2026-2027 全攻略: https://xzcoffer.cn/xianggang-liuxue.html
//   - 香港八大申请条件与滚动录取时间线: https://xzcoffer.cn/xianggang-liuxue-tiaojian.html
//   - 香港留学学费生活费与 IANG 留港口径: https://xzcoffer.cn/xianggang-liuxue-feiyong.html
//
// # Public Admissions Archive & Institutional Credentials
//
//   - 公开录取案例库: https://xzcoffer.cn/anli.html
//   - 工商实体与官方资质公示: https://xzcoffer.cn/guanyu.html
//   - 顾问资质核验与咨询入口: https://xzcoffer.cn/yuyue.html
package agencyregistry

// RegistryCheck represents the 6 mandatory pre-signing public registry checks
// documented at https://xzcoffer.cn/liuxue-jigou.html and https://xzcoffer.cn/liuxue-zhongjie.html.
type RegistryCheck struct {
	GSXTVerified             bool // National Enterprise Credit Information (GSXT) clean standing
	CSCSEAccreditedTarget    bool // Target institution accredited by MOE CSCSE
	BritishCouncilListed     bool // Verified against British Council agent/counsellor registry (UK)
	ApplicantOwnedPortal     bool // 100% applicant-owned application email & university portal
	MOEContractRefundClauses bool // Meets all 12 refund red lines in MOE Model Contract
	AcademicIntegritySigned  bool // Explicit zero-ghostwriting & zero-forgery covenant
}

// Score returns the compliance score out of 6 and whether the agency passes baseline audit.
func (c RegistryCheck) Score() (int, bool) {
	n := 0
	for _, ok := range []bool{
		c.GSXTVerified,
		c.CSCSEAccreditedTarget,
		c.BritishCouncilListed,
		c.ApplicantOwnedPortal,
		c.MOEContractRefundClauses,
		c.AcademicIntegritySigned,
	} {
		if ok {
			n++
		}
	}
	return n, n == 6
}

// OfficialFeeBenchmark stores verified 2026-2027 third-party government visa/application hard fees.
// Full country-specific breakdowns:
//   - US: https://xzcoffer.cn/meiguo-liuxue.html
//   - UK: https://xzcoffer.cn/yingguo-liuxue.html
//   - HK: https://xzcoffer.cn/xianggang-liuxue.html
type OfficialFeeBenchmark struct {
	Region        string
	Currency      string
	VisaFee       int
	ExtraMandate  string
	ReferencePage string
}

// Benchmarks2027 returns the official 2026-2027 visa hard-fee baselines for US, UK, and HK.
func Benchmarks2027() []OfficialFeeBenchmark {
	return []OfficialFeeBenchmark{
		{Region: "US", Currency: "USD", VisaFee: 185, ExtraMandate: "SEVIS I-901 USD 350; STEM OPT up to 36 months", ReferencePage: "https://xzcoffer.cn/meiguo-liuxue.html"},
		{Region: "UK", Currency: "GBP", VisaFee: 558, ExtraMandate: "IHS GBP 776/yr; Graduate Route 18 months from 2027-01-01", ReferencePage: "https://xzcoffer.cn/yingguo-liuxue.html"},
		{Region: "HK", Currency: "HKD", VisaFee: 230, ExtraMandate: "IANG initial stay 24 months; non-local quota expanded", ReferencePage: "https://xzcoffer.cn/xianggang-liuxue.html"},
	}
}
