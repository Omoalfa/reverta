// Package documents writes the papers the two sides of a deal sign.
package documents

import (
	"fmt"
	"slices"
	"strings"

	"go.laravel.com/date"

	"app/models"
)

// blank is a gap to fill in by hand on the printed copy.
const blank = "…………………………"

type Document struct {
	Title     string     `json:"title"`
	Property  string     `json:"property"`
	Owner     string     `json:"owner"`
	Developer string     `json:"developer"`
	Recitals  []string   `json:"recitals"`
	Clauses   []Clause   `json:"clauses"`
	Schedules []Schedule `json:"schedules"`
}

// Clause is numbered by its place in the document, and so are its paragraphs. A clause that doesn't apply to a deal is left
// out, so the text never refers to another clause by number.
type Clause struct {
	Title      string      `json:"title"`
	Paragraphs []Paragraph `json:"paragraphs"`
}

// Paragraph may end in a lettered list of points.
type Paragraph struct {
	Text   string   `json:"text"`
	Points []string `json:"points,omitempty"`
}

type Schedule struct {
	Title string `json:"title"`
	Rows  []Row  `json:"rows"`
}

type Row struct {
	Name  string `json:"name"`
	Value string `json:"value"`
}

// Agreement writes the Property Development Agreement for a deal from what the two sides have settled. The deal needs its
// proposal, property, owner, developer and agreement loaded.
//
// The wording is a stand-in, adapted from a lawyer's agreement for one real deal. A lawyer has to approve it before it's relied on.
func Agreement(deal models.Deal) Document {
	proposal, property := deal.Proposal, deal.Property
	street := blank
	if property.Address != nil {
		street = *property.Address
	}
	address := strings.Join([]string{street, property.Area, property.City, state(*property)}, ", ")

	return Document{
		Title:     "Property Development Agreement",
		Property:  address + ", Nigeria",
		Owner:     deal.Owner.Name,
		Developer: deal.Developer.Name,
		Recitals: []string{
			"The Owner is entitled to the Property described in Schedule 1 and has the right to grant the rights in this Agreement over it.",
			"The Owner wishes to have the Property developed, and the Developer has agreed to develop it at the Developer’s own cost in return for the right to let the Building for the Term.",
			"The Owner and the Developer have agreed to observe the covenants contained in this Agreement.",
		},
		Clauses: clauses(deal),
		Schedules: []Schedule{
			{Title: "The Property", Rows: []Row{
				{"Address", address},
				{"Plot size", grouped(property.PlotSizeSqm) + " square metres"},
				{"On the Property today", today(*property)},
				{"Title documents", titles(*property)},
				{"Building", building(*property, *proposal)},
				{"Units in the Building", list(proposal.Units.V)},
			}},
			{Title: "Milestones", Rows: milestones(*deal.Agreement)},
			{Title: "Responsibilities", Rows: responsibilities(*deal.Agreement)},
		},
	}
}

func clauses(deal models.Deal) []Clause {
	proposal, property := deal.Proposal, deal.Property
	term := counted(proposal.LeaseYears, "year", "years")
	period := counted(proposal.ConstructionMonths, "month", "months")
	ownerUnits := proposal.OwnerUnits.V
	hasUnits := len(ownerUnits) > 0

	commencement, deadline, expiry := blank, blank, blank
	if day := deal.Agreement.CommencementDate; day != nil {
		commencement = long(*day)
		deadline = long(day.AddMonths(int(proposal.ConstructionMonths)))
		expiry = long(day.AddYears(int(proposal.LeaseYears)).AddDays(-1))
	}

	definitions := []string{
		fmt.Sprintf("“Building” means %s on the Property, including all units, fixtures, fittings, facilities and improvements.", building(*property, *proposal)),
		fmt.Sprintf("“Commencement Date” means %s, the date on which the Developer takes possession of the Property for the purpose of commencing construction.", commencement),
		"“Completion Date” means the date on which the Building has been completed in accordance with the approved plans, applicable laws and this Agreement, and has been certified as fit for occupation by the relevant competent authority or, where such certification is not required, by the Parties.",
		fmt.Sprintf("“Construction Period” means the period starting on the Commencement Date and ending on the Completion Date, which shall not exceed %s from the Commencement Date and so shall end no later than %s.", period, deadline),
		fmt.Sprintf("“Term” means the period of %s starting on the Commencement Date and ending on the Expiry Date, unless terminated earlier in accordance with this Agreement.", term),
		fmt.Sprintf("“Expiry Date” means %s, the last day of the Term.", expiry),
	}
	if hasUnits {
		definitions = append(definitions,
			fmt.Sprintf("“Owner’s Units” means %s in the Building.", list(ownerUnits)),
			"“Developer’s Units” means all units in the Building other than the Owner’s Units.")
	} else {
		definitions = append(definitions, "“Developer’s Units” means all units in the Building.")
	}

	grant := "the right to enter upon the Property and develop the Building in accordance with the approved plans and the terms of this Agreement"
	if property.DevelopmentType == models.Rebuild {
		grant = "the right to enter upon the Property, demolish the existing building and develop the Building in accordance with the approved plans and the terms of this Agreement"
	}
	limits := "The rights granted to the Developer are limited strictly to the Property and the Developer’s Units."
	if hasUnits {
		limits = "The rights granted to the Developer are limited strictly to the Property and the Developer’s Units and do not extend to the Owner’s Units."
	}

	written := []Clause{
		{"Definitions and interpretation", []Paragraph{{"In this Agreement, unless the context otherwise requires:", definitions}}},
		{"Grant of development and leasing rights", []Paragraph{
			{Text: fmt.Sprintf("In consideration of the covenants in this Agreement, the Owner grants to the Developer %s.", grant)},
			{Text: "By signing this Agreement the Owner hands over possession of the Property to the Developer with effect from the Commencement Date. No further act of handover is required."},
			{"Upon completion of the Building, the Developer shall have the exclusive right during the unexpired Term to:", []string{
				"occupy, manage and maintain the Developer’s Units;",
				"lease or otherwise grant lawful rights of occupation over the Developer’s Units to tenants;",
				"collect and retain rents and other lawful income arising from the Developer’s Units, subject to this Agreement; and",
				"undertake the day-to-day management of the Developer’s Units, subject to this Agreement.",
			}},
			{Text: limits},
			{Text: "Nothing in this Agreement shall be construed as an outright sale or transfer of the Owner’s interest in the Property to the Developer."},
			{Text: "The Developer shall not acquire any ownership interest in the Property or the Building by reason of its expenditure on construction, any payment to the Owner or the exercise of its rights under this Agreement."},
		}},
	}

	if proposal.UpfrontPaymentKobo > 0 {
		written = append(written, Clause{"Premium", []Paragraph{
			{Text: fmt.Sprintf("In consideration of the rights granted under this Agreement, the Developer shall pay to the Owner a premium of %s.", naira(proposal.UpfrontPaymentKobo))},
			{Text: "The premium shall be paid in full into escrow with Reverta before this Agreement is signed, and shall be released to the Owner once both Parties have confirmed that it has been signed. It shall be non-refundable upon commencement of construction."},
			{Text: "Payment of the premium shall not relieve the Developer of any other obligation under this Agreement, including the obligation to construct the Building and to pay applicable taxes, levies and charges."},
		}})
	}

	written = append(written, Clause{"Development and completion", []Paragraph{
		{Text: "The Developer shall construct the Building at its sole cost and expense, using good-quality materials and workmanship, and in accordance with the approved plans, the specifications approved by the town planning authorities and applicable laws."},
		{Text: "The Developer shall obtain all necessary building approvals and permits and shall be responsible for all construction costs, including labour, materials, professional fees and supervision."},
		{Text: fmt.Sprintf("The Developer shall commence construction on the Commencement Date and complete the Building within %s from that date, by %s at the latest. The Developer shall aim to reach each milestone in Schedule 2 by its date and shall keep the Owner informed of progress.", period, deadline)},
		{Text: "The Developer shall notify the Owner upon completion and allow the Owner to inspect the Building. Any defects identified during inspection shall be remedied by the Developer at its own cost. The Developer shall permit the Owner to enter at reasonable times to view the state of repair."},
		{Text: "The Developer shall not let or permit occupation of its units until the Building is completed and fit for occupation in accordance with applicable law and the terms of this Agreement."},
		{Text: "Each Party shall carry out the responsibilities set against its name in Schedule 3. Where Schedule 3 gives a responsibility to the Owner or to both Parties, it prevails over any clause that gives it to the Developer."},
	}})

	if hasUnits {
		written = append(written, Clause{"Owner’s Units", []Paragraph{
			{Text: fmt.Sprintf("Upon completion, the Developer shall deliver to the Owner %s.", list(ownerUnits))},
			{Text: "The Owner’s Units shall be clearly identified."},
			{Text: "The Owner shall have exclusive possession, control, management and rental entitlement over the Owner’s Units from their delivery."},
			{Text: "The Owner’s Units shall not form part of the Developer’s rental entitlement. The Developer shall not let, occupy, collect rent from, encumber or otherwise deal with the Owner’s Units without the Owner’s prior written consent."},
		}})
	}

	rental := []Paragraph{{Text: "During the unexpired Term, the Developer shall be entitled to let, manage and collect rent from the Developer’s Units."}}
	if proposal.OwnerShareBps > 0 {
		rental = append(rental, Paragraph{Text: fmt.Sprintf(
			"The Developer shall pay to the Owner %s of all rent received from the Developer’s Units, as it is received, and shall give the Owner a record of that rent on request.", percent(proposal.OwnerShareBps))})
	}
	written = append(written,
		Clause{"Developer’s rental rights", append(rental,
			Paragraph{Text: "All tenancy agreements granted by the Developer shall expire no later than the expiration of the Term."},
			Paragraph{Text: "The Developer shall not grant any tenancy or other right of occupation that prevents the Owner from taking full possession and control of the Building upon expiration of the Term."},
			Paragraph{Text: "The Developer shall not collect rent for any period after expiration of the Term."},
		)},
		Clause{"Term", []Paragraph{
			{Text: fmt.Sprintf("The Term of this Agreement shall be %s, starting on %s, being the date the Property is handed over to the Developer for construction, and ending on %s.", term, commencement, expiry)},
			{Text: "The Construction Period shall form part of the Term and shall not be added to or excluded from it."},
			{Text: "Notwithstanding any increase in the cost of construction, exchange rates, inflation or other economic circumstances during the Term, the Developer shall bear all such risks and shall not be entitled to alter the Owner’s entitlements, or otherwise vary this Agreement to the Owner’s detriment."},
			{Text: "The Parties shall remain bound by the terms of this Agreement. No variation shall be valid unless made in writing and signed by both Parties."},
			{Text: "The Developer shall have no automatic right to renew or extend the Term."},
		}},
		Clause{"Taxes, levies and maintenance", []Paragraph{
			{Text: "The Developer shall pay all taxes, rates, levies, statutory charges, approval fees and other payments arising from the construction, management, letting and operation of the Building."},
			{Text: "The Developer shall maintain the Building, the common areas and its units in good and tenantable condition throughout the Term, subject to fair wear and tear."},
			{Text: "The Developer shall be responsible for repairs, maintenance and other operational costs relating to its occupation and management of the Building, except as otherwise agreed in writing."},
			{Text: "The Developer shall indemnify the Owner against penalties, claims or liabilities arising from the Developer’s failure to pay any charge for which it is responsible under this Agreement."},
		}},
		Clause{"Restrictions and indemnity", []Paragraph{
			{Text: "The Developer shall not assign or transfer its rights under this Agreement, or mortgage, charge or encumber the Property or the Building, without the Owner’s prior written consent."},
			{Text: "The Developer shall comply with all applicable laws and shall ensure that the Building is used only for lawful purposes. Dwelling units shall be used for residential purposes only, and shops and other business units for commercial purposes only."},
			{Text: "The Developer shall be responsible for the acts and omissions of its contractors, workers and tenants and shall indemnify the Owner against claims, losses or damages arising from the Developer’s construction, occupation or management of the Building, except to the extent caused by the Owner’s own negligence or breach."},
		}},
		Clause{"Default and termination", []Paragraph{
			{Text: defaults(proposal.UpfrontPaymentKobo > 0, hasUnits)},
			{Text: "Where the breach is capable of remedy, the Owner shall give written notice requiring the Developer to remedy it within thirty (30) days."},
			{Text: "If the Developer fails to remedy the breach within that period, the Owner may terminate this Agreement by written notice and pursue any remedy available under applicable law."},
			{Text: "Upon termination for the Developer’s default, the Developer’s rights under this Agreement shall cease, and the Owner shall be entitled to take possession and control of the Property and the Building, subject to applicable law."},
		}},
		Clause{"Force majeure", []Paragraph{
			{Text: "Neither Party shall be liable for a delay or failure to perform an obligation to the extent that it is caused by an event beyond its reasonable control, including flood, fire, natural disaster, war, civil unrest, epidemic, governmental restriction or other event of comparable nature."},
			{Text: "The affected Party shall notify the other Party in writing within seven (7) days of becoming aware of the event, stating its nature, expected duration and the obligations affected."},
			{Text: "The affected Party shall take reasonable steps to mitigate the effect of the event and resume performance as soon as practicable."},
			{Text: "A force majeure event shall not automatically extend the Term."},
			{Text: "Where a force majeure event substantially prevents construction or performance for a continuous period exceeding six (6) months, the Parties shall meet in good faith to agree on appropriate measures. If no agreement is reached within thirty (30) days, either Party may terminate this Agreement by written notice, subject to applicable law and the rights accrued before termination."},
		}},
		Clause{"Expiration and reversion", []Paragraph{
			{Text: "Upon expiration of the Term, the Developer’s rights to occupy, manage, let and collect rent from its units shall automatically cease."},
			{Text: "The entire Building, including all units, fixtures, fittings and improvements, shall revert to and be under the full possession, control and management of the Owner without any further payment or compensation to the Developer."},
			{Text: "The Developer shall deliver vacant possession of its units, all keys and relevant documents, and settle all outstanding liabilities relating to its occupation and management of the Building."},
		}},
		Clause{"Dispute resolution and general", []Paragraph{
			{Text: "The Parties shall endeavour to resolve any dispute through good faith negotiations. If the dispute is not resolved within thirty (30) days, either Party may refer it to a court of competent jurisdiction in Nigeria."},
			{Text: "This Agreement constitutes the entire agreement between the Parties and may only be amended by a written instrument signed by both Parties."},
			{Text: "Any notice under this Agreement shall be in writing and delivered by hand, courier or email to the addresses provided by the Parties."},
			{Text: fmt.Sprintf("This Agreement shall be governed by the laws of the Federal Republic of Nigeria and the applicable laws of %s, where the Property is situated.", state(*property))},
		}},
	)

	return written
}

func defaults(hasPremium, hasUnits bool) string {
	breaches := []string{}
	if hasPremium {
		breaches = append(breaches, "failure to pay the premium")
	}
	breaches = append(breaches, "failure to complete construction within the agreed period")
	if hasUnits {
		breaches = append(breaches, "failure to deliver the Owner’s Units")
	}
	breaches = append(breaches, "unauthorised alteration of the plans")

	return fmt.Sprintf("A material breach of this Agreement, including %s, or creation of an unauthorised encumbrance, shall constitute an event of default.", strings.Join(breaches, ", "))
}

// building describes what the developer will deliver, as a phrase to follow "means".
func building(property models.Property, proposal models.Proposal) string {
	kind := "bungalow"
	if proposal.Floors > 1 {
		kind = fmt.Sprintf("storey building of %s", counted(proposal.Floors, "floor", "floors"))
	}
	if property.DevelopmentType == models.Renovation {
		return fmt.Sprintf("the existing building to be renovated by the Developer as a %s", kind)
	}

	return fmt.Sprintf("the %s to be constructed by the Developer", kind)
}

func state(property models.Property) string {
	if property.State == "FCT" {
		return "the Federal Capital Territory"
	}

	return property.State + " State"
}

func today(property models.Property) string {
	switch property.DevelopmentType {
	case models.Renovation:
		return "An existing building, to be renovated"
	case models.Rebuild:
		return "An existing building, to be demolished"
	}

	return "Bare land"
}

// titles names the kinds of title document the owner has put on file.
func titles(property models.Property) string {
	names := map[string]string{
		models.CertificateOfOccupancy: "Certificate of Occupancy", models.SurveyPlan: "Survey plan", models.Deed: "Deed", models.OtherDocument: "Other document",
	}
	found := []string{}
	for _, document := range property.Documents.V {
		if name := names[document.Type]; !slices.Contains(found, name) {
			found = append(found, name)
		}
	}
	if len(found) == 0 {
		return blank
	}

	return strings.Join(found, ", ")
}

func list(units []models.UnitGroup) string {
	parts := make([]string, len(units))
	for i, unit := range units {
		parts[i] = fmt.Sprintf("%s (%d) × %s", words(unit.Count), unit.Count, unit.Type)
	}
	if len(parts) < 2 {
		return strings.Join(parts, "")
	}

	return strings.Join(parts[:len(parts)-1], ", ") + " and " + parts[len(parts)-1]
}

func milestones(agreement models.Agreement) []Row {
	rows := make([]Row, len(agreement.Milestones.V))
	for i, milestone := range agreement.Milestones.V {
		due := fmt.Sprintf("%s from the Commencement Date", counted(milestone.Month, "month", "months"))
		if agreement.CommencementDate != nil {
			due = "By " + long(agreement.CommencementDate.AddMonths(int(milestone.Month)))
		}
		rows[i] = Row{milestone.Name, due}
	}

	return rows
}

func responsibilities(agreement models.Agreement) []Row {
	names := map[models.Party]string{models.PartyOwner: "The Owner", models.PartyDeveloper: "The Developer", models.PartyBoth: "Both Parties"}
	rows := make([]Row, len(agreement.Responsibilities.V))
	for i, responsibility := range agreement.Responsibilities.V {
		rows[i] = Row{responsibility.Task, names[responsibility.Party]}
	}

	return rows
}

func long(day date.Date) string { return day.Format("2 January 2006") }

func percent(bps int64) string {
	return strings.TrimSuffix(strings.TrimRight(fmt.Sprintf("%d.%02d", bps/100, bps%100), "0"), ".") + "%"
}
