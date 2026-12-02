package main

// 仓库不内置任何规则/GeoIP 数据；测试使用 testdata 下的最小夹具，
// 与用户通过 -file / -direct_domains 自行加载的方式一致。
func init() {
	*filename = "testdata/GeoLite2-Country.mmdb"
	*chinaDomains = "testdata/direct-domains.txt"
}
