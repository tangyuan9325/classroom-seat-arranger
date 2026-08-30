package seat

import (
	"bufio"
	"encoding/csv"
	"io"
	"sort"
	"strconv"
	"strings"
)

// DefaultStudents 内置 2706 班 44 名学生（学号/姓名/性别，来自名单）。
func DefaultStudents() []Student {
	rows := [][3]string{
		{"2", "gsl", "女"}, {"3", "lzy", "女"}, {"4", "ljx", "女"},
		{"6", "wzy", "女"}, {"7", "yqy", "女"}, {"8", "yxr", "女"},
		{"9", "zqh", "女"}, {"43", "xyc", "女"}, {"44", "ytx", "女"},
		{"11", "crm", "男"}, {"12", "czh", "男"}, {"13", "zzt", "男"},
		{"14", "gg", "男"}, {"15", "hbw", "男"}, {"16", "hzy", "男"},
		{"17", "hyx", "男"}, {"18", "lhz", "男"}, {"19", "lcy", "男"},
		{"20", "lyh2", "男"}, {"21", "lyh", "男"}, {"22", "lxh", "男"},
		{"23", "mlx", "男"}, {"24", "syt", "男"}, {"25", "sjz", "男"},
		{"26", "shz", "男"}, {"27", "try", "男"}, {"28", "wch", "男"},
		{"29", "wzh", "男"}, {"30", "whr", "男"}, {"31", "wjl", "男"},
		{"32", "wmh", "男"}, {"33", "xsy", "男"}, {"34", "yjh", "男"},
		{"35", "ys", "男"}, {"36", "ztm", "男"}, {"37", "zhr", "男"},
		{"38", "ztx", "男"}, {"39", "zzc", "男"}, {"40", "zsz", "男"},
		{"41", "zyq", "男"}, {"42", "zzh", "男"}, {"45", "fgb", "男"},
		{"46", "yjy", "男"}, {"47", "zyx", "男"},
	}
	out := make([]Student, 0, len(rows))
	for _, r := range rows {
		no, _ := strconv.Atoi(r[0])
		out = append(out, Student{Name: r[1], Gender: NormalizeGender(r[2]), No: no})
	}
	return out
}

// ParseRosterCSV 解析名单 CSV。
// 表头：no,name,gender[,height]
func ParseRosterCSV(r io.Reader) ([]Student, error) {
	cr := csv.NewReader(bufio.NewReader(r))
	cr.TrimLeadingSpace = true
	all, err := cr.ReadAll()
	if err != nil {
		return nil, err
	}
	var sts []Student
	seen := map[string]bool{}
	for i, row := range all {
		if i == 0 && len(row) > 0 && (strings.EqualFold(row[0], "no") || strings.EqualFold(row[0], "学号")) {
			continue
		}
		if len(row) < 3 {
			continue
		}
		var s Student
		s.No, _ = strconv.Atoi(strings.TrimSpace(row[0]))
		s.Name = strings.TrimSpace(row[1])
		if s.Name == "" {
			continue
		}
		s.Gender = NormalizeGender(row[2])
		if len(row) >= 4 {
			s.Height, _ = strconv.ParseFloat(strings.TrimSpace(row[3]), 64)
		}
		if !seen[s.Name] {
			sts = append(sts, s)
			seen[s.Name] = true
		}
	}
	sort.SliceStable(sts, func(i, j int) bool { return sts[i].No < sts[j].No })
	return sts, nil
}

// ParseSurveyCSV 解析调查结果 CSV（可包含名单与偏好）。
// 表头：name,gender,no,seatmate_pref(逗号分隔按序),single_desk,row_pref,col_pref,weight_seatmate,weight_pos,height
// row_pref: 前/中/后 或 -1/0/1；col_pref: 左/中/右 或 -1/0/1
func ParseSurveyCSV(r io.Reader) ([]Student, error) {
	cr := csv.NewReader(bufio.NewReader(r))
	cr.TrimLeadingSpace = true
	all, err := cr.ReadAll()
	if err != nil {
		return nil, err
	}
	var sts []Student
	seen := map[string]bool{}
	for i, row := range all {
		if i == 0 {
			continue
		}
		if len(row) < 2 {
			continue
		}
		var s Student
		s.Name = strings.TrimSpace(row[0])
		if s.Name == "" {
			continue
		}
		if len(row) > 1 {
			s.Gender = NormalizeGender(row[1])
		}
		if len(row) > 2 {
			s.No, _ = strconv.Atoi(strings.TrimSpace(row[2]))
		}
		if len(row) > 3 && strings.TrimSpace(row[3]) != "" {
			for _, n := range strings.Split(row[3], "|") {
				n = strings.TrimSpace(n)
				if n != "" {
					s.SeatmatePref = append(s.SeatmatePref, n)
				}
			}
		}
		if len(row) > 4 {
			s.SingleDesk = strings.EqualFold(strings.TrimSpace(row[4]), "true") || strings.TrimSpace(row[4]) == "1"
		}
		if len(row) > 5 {
			s.RowPref = parseZone(strings.TrimSpace(row[5]))
		}
		if len(row) > 6 {
			s.ColPref = parseZone(strings.TrimSpace(row[6]))
		}
		if len(row) > 7 {
			s.WeightSeatmate, _ = strconv.Atoi(strings.TrimSpace(row[7]))
		}
		if len(row) > 8 {
			s.WeightPos, _ = strconv.Atoi(strings.TrimSpace(row[8]))
		}
		if len(row) > 9 {
			s.Height, _ = strconv.ParseFloat(strings.TrimSpace(row[9]), 64)
		}
		if !seen[s.Name] {
			sts = append(sts, s)
			seen[s.Name] = true
		}
	}
	return sts, nil
}

func parseZone(v string) int {
	switch v {
	case "前", "前排", "front", "-1":
		return -1
	case "后", "后排", "back", "1":
		return 1
	case "左", "左侧", "left":
		return -1
	case "右", "右侧", "right":
		return 1
	case "中", "中排", "中部", "middle", "0":
		return 0
	}
	return 0
}

// ExportCSV 导出座位表 CSV。
func ExportCSV(cr *ClassRoom) string {
	var b strings.Builder
	bw := bufio.NewWriter(&b)
	w := csv.NewWriter(bw)
	w.Write([]string{"行", "列", "学号", "姓名", "性别", "身高(cm)", "区域"})
	for r := 0; r < cr.Layout.Rows; r++ {
		for c := 0; c < cr.Layout.Cols; c++ {
			cell := cr.GridFor(r, c)
			if cell == nil || cell.Empty {
				continue
			}
			st := cell.Student
			zone := "旁"
			if cr.Layout.IsMiddleCol(c) {
				zone = "中"
			}
			row := []string{
				strconv.Itoa(r + 1), strconv.Itoa(c + 1),
				strconv.Itoa(st.No), st.Name, st.Gender,
			}
			h := ""
			if st.Height > 0 {
				h = strconv.FormatFloat(st.Height, 'f', 1, 64)
			}
			row = append(row, h, zone)
			w.Write(row)
		}
	}
	w.Flush()
	bw.Flush()
	return b.String()
}

// ExportCSVRoster 导出名单（含偏好占位列）。
func ExportCSVRoster(sts []Student) string {
	var b strings.Builder
	bw := bufio.NewWriter(&b)
	w := csv.NewWriter(bw)
	w.Write([]string{"name", "gender", "no", "seatmate_pref(用|分隔)", "single_desk", "row_pref", "col_pref", "weight_seatmate", "weight_pos", "height"})
	for i := range sts {
		w.Write([]string{
			sts[i].Name, sts[i].Gender, strconv.Itoa(sts[i].No),
			strings.Join(sts[i].SeatmatePref, "|"),
			strconv.FormatBool(sts[i].SingleDesk),
			strconv.Itoa(sts[i].RowPref), strconv.Itoa(sts[i].ColPref),
			strconv.Itoa(sts[i].WeightSeatmate), strconv.Itoa(sts[i].WeightPos),
			strconv.FormatFloat(sts[i].Height, 'f', 1, 64),
		})
	}
	w.Flush()
	bw.Flush()
	return b.String()
}
