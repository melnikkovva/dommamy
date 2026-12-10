package mysql

import (
	"database/sql"

	"backend/internal/report"
)

type Repo struct {
	db *sql.DB
}

func NewRepo(db *sql.DB) *Repo {
	return &Repo{db: db}
}

func (r *Repo) AidRows(from, to string) ([]report.AidRow, error) {
	rows, err := r.db.Query(
		"SELECT DATE_FORMAT(h.created_at, '%Y-%m-%d'), h.mother_id, CONCAT(m.last_name, ' ', m.first_name), h.kind, h.`sum`, h.check_url "+
			"FROM help_items h JOIN mother m ON m.id = h.mother_id "+
			"WHERE h.created_at >= ? AND h.created_at < DATE_ADD(?, INTERVAL 1 DAY) "+
			"ORDER BY h.created_at DESC, h.id DESC", from, to)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	result := []report.AidRow{}
	for rows.Next() {
		var a report.AidRow
		if err := rows.Scan(&a.Date, &a.MotherId, &a.Mother, &a.Kind, &a.Sum, &a.CheckUrl); err != nil {
			return nil, err
		}
		result = append(result, a)
	}
	return result, rows.Err()
}

func (r *Repo) AidTotals(from, to string) ([]report.KindTotal, error) {
	rows, err := r.db.Query(
		"SELECT kind, COUNT(*), COALESCE(SUM(`sum`), 0) FROM help_items "+
			"WHERE created_at >= ? AND created_at < DATE_ADD(?, INTERVAL 1 DAY) GROUP BY kind ORDER BY kind", from, to)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	result := []report.KindTotal{}
	for rows.Next() {
		var t report.KindTotal
		if err := rows.Scan(&t.Kind, &t.Count, &t.Sum); err != nil {
			return nil, err
		}
		result = append(result, t)
	}
	return result, rows.Err()
}

func (r *Repo) DonorRows(from, to string) ([]report.DonorRow, error) {
	rows, err := r.db.Query(
		`SELECT d.name, d.phone, d.email,
		        COALESCE(SUM(CASE WHEN n.donation_type = 'money' THEN n.amount ELSE 0 END), 0),
		        COALESCE(SUM(CASE WHEN n.donation_type = 'goods' THEN n.quantity ELSE 0 END), 0)
		 FROM donor d JOIN donation n ON n.donor_id = d.id
		 WHERE n.donated_at >= ? AND n.donated_at < DATE_ADD(?, INTERVAL 1 DAY)
		 GROUP BY d.id
		 ORDER BY d.name`, from, to)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	result := []report.DonorRow{}
	for rows.Next() {
		var d report.DonorRow
		if err := rows.Scan(&d.Name, &d.Phone, &d.Email, &d.Money, &d.GoodsQuantity); err != nil {
			return nil, err
		}
		result = append(result, d)
	}
	return result, rows.Err()
}

func (r *Repo) ChildrenRows(ageFrom, ageTo string) ([]report.ChildrenRow, error) {
	where := ""
	args := []interface{}{}
	if ageFrom != "" {
		where += " AND TIMESTAMPDIFF(YEAR, c.birth_date, CURRENT_DATE()) >= ?"
		args = append(args, ageFrom)
	}
	if ageTo != "" {
		where += " AND TIMESTAMPDIFF(YEAR, c.birth_date, CURRENT_DATE()) <= ?"
		args = append(args, ageTo)
	}
	rows, err := r.db.Query(
		`SELECT CONCAT_WS(' ', NULLIF(m.last_name, ''), NULLIF(m.first_name, '')),
		        CONCAT_WS(' ', NULLIF(c.last_name, ''), NULLIF(c.first_name, ''), NULLIF(c.patronymic, '')),
		        TIMESTAMPDIFF(YEAR, c.birth_date, CURRENT_DATE())
		 FROM child c JOIN mother m ON m.id = c.mother_id
		 WHERE 1 = 1`+where+`
		 ORDER BY m.last_name, m.first_name, c.last_name, c.first_name, c.patronymic`, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	result := []report.ChildrenRow{}
	for rows.Next() {
		var child report.ChildrenRow
		if err := rows.Scan(&child.Parent, &child.Child, &child.Age); err != nil {
			return nil, err
		}
		result = append(result, child)
	}
	return result, rows.Err()
}

func (r *Repo) EventRows(from, to string) ([]report.EventRow, error) {
	rows, err := r.db.Query(
		"SELECT DATE_FORMAT(e.starts_at, '%Y-%m-%d %H:%i'), e.title, t.name, e.place, p.mother_id, CONCAT(m.last_name, ' ', m.first_name), p.attendance_status "+
			"FROM participation p JOIN event e ON e.id = p.event_id JOIN event_type t ON t.id = e.type_id JOIN mother m ON m.id = p.mother_id "+
			"WHERE e.starts_at >= ? AND e.starts_at < DATE_ADD(?, INTERVAL 1 DAY) "+
			"ORDER BY e.starts_at DESC, m.last_name", from, to)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	result := []report.EventRow{}
	for rows.Next() {
		var e report.EventRow
		if err := rows.Scan(&e.When, &e.Title, &e.Type, &e.Place, &e.MotherId, &e.Mother, &e.Status); err != nil {
			return nil, err
		}
		result = append(result, e)
	}
	return result, rows.Err()
}

func (r *Repo) MotherRows(from, to, problemType string) ([]report.MotherRow, error) {
	where := ""
	args := []interface{}{from, to}
	if problemType != "" {
		where = "AND COALESCE(p.problem_type, '') = ?"
		args = append(args, problemType)
	}
	rows, err := r.db.Query(
		"SELECT m.id, CONCAT(m.last_name, ' ', m.first_name), m.phone, DATE_FORMAT(m.created_at, '%Y-%m-%d'), "+
			"(SELECT COUNT(*) FROM child c WHERE c.mother_id = m.id), "+
			"COALESCE(p.situation, ''), COALESCE(p.problem_type, ''), COALESCE(p.income_source, ''), COALESCE(p.income_amount, 0), COALESCE(p.status, ''), "+
			"COALESCE((SELECT s.status FROM mother_status_history s WHERE s.mother_id = m.id ORDER BY s.id DESC LIMIT 1), 'review'), "+
			"(SELECT COUNT(*) FROM help_items i WHERE i.mother_id = m.id), "+
			"(SELECT COUNT(*) FROM help_request hr WHERE hr.mother_id = m.id), "+
			"(SELECT COUNT(*) FROM consultation cn WHERE cn.mother_id = m.id AND cn.status = 'completed'), "+
			"(SELECT COUNT(*) FROM consultation cn WHERE cn.mother_id = m.id AND cn.specialist_type = 'psychologist' AND cn.status = 'completed'), "+
			"(SELECT COUNT(*) FROM consultation cn WHERE cn.mother_id = m.id AND cn.specialist_type = 'lawyer' AND cn.status = 'completed'), "+
			"(SELECT COUNT(*) FROM consultation cn WHERE cn.mother_id = m.id AND cn.specialist_type = 'priest' AND cn.status = 'completed'), "+
			"(SELECT COUNT(*) FROM consultation cn WHERE cn.mother_id = m.id AND cn.specialist_type = 'employment' AND cn.status = 'completed'), "+
			"(SELECT COUNT(*) FROM participation pt WHERE pt.mother_id = m.id) "+
			"FROM mother m LEFT JOIN mother_profile p ON p.mother_id = m.id "+
			"WHERE m.created_at >= ? AND m.created_at < DATE_ADD(?, INTERVAL 1 DAY) "+where+" ORDER BY m.id", args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	result := []report.MotherRow{}
	for rows.Next() {
		var m report.MotherRow
		err := rows.Scan(&m.Id, &m.Name, &m.Phone, &m.Registered, &m.Children, &m.Situation, &m.ProblemType,
			&m.IncomeSource, &m.Income, &m.ProfileStatus, &m.Status, &m.HelpCount,
			&m.RequestCount, &m.ConsultationCount,
			&m.PsychologistCount, &m.LawyerCount, &m.PriestCount, &m.EmploymentCount,
			&m.EventCount)
		if err != nil {
			return nil, err
		}
		result = append(result, m)
	}
	return result, rows.Err()
}

func (r *Repo) ProblemTypeTotals(from, to, problemType string) ([]report.ProblemTypeTotal, error) {
	where := ""
	args := []interface{}{from, to}
	if problemType != "" {
		where = "AND COALESCE(p.problem_type, '') = ?"
		args = append(args, problemType)
	}
	rows, err := r.db.Query(
		"SELECT COALESCE(p.problem_type, ''), COUNT(*) FROM mother m "+
			"LEFT JOIN mother_profile p ON p.mother_id = m.id "+
			"WHERE m.created_at >= ? AND m.created_at < DATE_ADD(?, INTERVAL 1 DAY) "+where+" "+
			"GROUP BY COALESCE(p.problem_type, '') ORDER BY COUNT(*) DESC", args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	result := []report.ProblemTypeTotal{}
	for rows.Next() {
		var t report.ProblemTypeTotal
		if err := rows.Scan(&t.ProblemType, &t.Count); err != nil {
			return nil, err
		}
		result = append(result, t)
	}
	return result, rows.Err()
}
