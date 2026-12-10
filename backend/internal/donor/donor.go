package donor

import (
	"strings"
	"time"
)

const (
	KindPerson  = "person"
	KindCompany = "company"

	DonationMoney = "money"
	DonationGoods = "goods"
)

type Donor struct {
	Id        int
	Name      string
	Kind      string
	Phone     string
	Email     string
	Comment   string
	CreatedAt time.Time
}

type Summary struct {
	Donor
	Total         int
	Count         int
	GoodsQuantity int
}

type Donation struct {
	Id              int
	DonorId         int
	Type            string
	Amount          int
	ItemDescription string
	Quantity        int
	Date            string
	Comment         string
	CreatedAt       time.Time
}

func (d *Donor) Validate() error {
	d.Name = strings.TrimSpace(d.Name)
	d.Phone = strings.TrimSpace(d.Phone)
	d.Email = strings.TrimSpace(d.Email)
	d.Comment = strings.TrimSpace(d.Comment)
	if d.Name == "" {
		return ErrorName
	}
	if d.Kind != KindPerson && d.Kind != KindCompany {
		return ErrorKind
	}
	if d.Email != "" && !strings.Contains(d.Email, "@") {
		return ErrorEmail
	}
	return nil
}

func NewDonation(donorId int, donationType string, amount int, itemDescription string, quantity int, date, comment string, now time.Time) (*Donation, error) {
	if donationType == "" {
		donationType = DonationMoney
	}
	switch donationType {
	case DonationMoney:
		if amount <= 0 {
			return nil, ErrorAmount
		}
	case DonationGoods:
		itemDescription = strings.TrimSpace(itemDescription)
		if itemDescription == "" {
			return nil, ErrorItemDescription
		}
		if quantity <= 0 {
			return nil, ErrorQuantity
		}
		amount = 0
	default:
		return nil, ErrorDonationType
	}
	today := now.Format("2006-01-02")
	date = strings.TrimSpace(date)
	if date == "" {
		date = today
	}
	if _, err := time.Parse("2006-01-02", date); err != nil || date > today {
		return nil, ErrorDate
	}
	return &Donation{
		DonorId:         donorId,
		Type:            donationType,
		Amount:          amount,
		ItemDescription: itemDescription,
		Quantity:        quantity,
		Date:            date,
		Comment:         strings.TrimSpace(comment),
		CreatedAt:       now,
	}, nil
}
