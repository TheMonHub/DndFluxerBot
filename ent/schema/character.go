package schema

import (
	"time"

	"entgo.io/ent"
	"entgo.io/ent/schema/field"
)

type Counter struct {
	Current int `json:"current"`
	Max     int `json:"max"`
}

type CustomAttack struct {
	Name        string `json:"name"`
	AttackBonus int    `json:"attack_bonus"`
	DamageDice  string `json:"damage_dice"`
}

type Character struct {
	ent.Schema
}

func profField(name string) ent.Field {
	return field.Enum(name).
		Values("none", "proficient", "expertise").
		Default("none")
}

func (Character) Fields() []ent.Field {
	return []ent.Field{
		field.String("user_id").NotEmpty(),
		field.String("campaign_id").Optional(),

		field.Bytes("portrait").Optional(),
		field.Bytes("token").Optional(),
		field.Bytes("avatar").Optional(),

		field.String("name").NotEmpty(),
		field.String("race").Optional(),
		field.String("class").Optional(),
		field.Int("level").Default(1).Min(1).Max(20),
		field.String("deity").Optional(),
		field.String("alignment").Optional(),
		field.String("background").Optional(),

		field.Int("strength").Default(10),
		field.Int("dexterity").Default(10),
		field.Int("constitution").Default(10),
		field.Int("intelligence").Default(10),
		field.Int("wisdom").Default(10),
		field.Int("charisma").Default(10),

		field.Int("max_hp").Default(10),
		field.Int("current_hp").Default(10),
		field.Int("temp_hp").Default(0),
		field.Int("armor_class").Default(10),
		field.Int("speed").Default(30),
		field.Int("death_successes").Default(0).Min(0).Max(3),
		field.Int("death_failures").Default(0).Min(0).Max(3),

		profField("str_save"),
		profField("dex_save"),
		profField("con_save"),
		profField("int_save"),
		profField("wis_save"),
		profField("cha_save"),

		profField("acrobatics"),
		profField("animal_handling"),
		profField("arcana"),
		profField("athletics"),
		profField("deception"),
		profField("history"),
		profField("insight"),
		profField("intimidation"),
		profField("investigation"),
		profField("medicine"),
		profField("nature"),
		profField("perception"),
		profField("performance"),
		profField("persuasion"),
		profField("religion"),
		profField("sleight_of_hand"),
		profField("stealth"),
		profField("survival"),

		field.String("other_proficiencies").Optional(),

		field.Int("strength_modifier").Default(0),
		field.Int("dexterity_modifier").Default(0),
		field.Int("constitution_modifier").Default(0),
		field.Int("intelligence_modifier").Default(0),
		field.Int("wisdom_modifier").Default(0),
		field.Int("charisma_modifier").Default(0),

		field.Int("armor_class_modifier").Default(0),
		field.Int("initiative_modifier").Default(0),
		field.Int("speed_modifier").Default(0),
		field.Int("max_hp_modifier").Default(0),
		field.Int("proficiency_bonus_modifier").Default(0),

		field.Int("str_save_modifier").Default(0),
		field.Int("dex_save_modifier").Default(0),
		field.Int("con_save_modifier").Default(0),
		field.Int("int_save_modifier").Default(0),
		field.Int("wis_save_modifier").Default(0),
		field.Int("cha_save_modifier").Default(0),

		field.Int("acrobatics_modifier").Default(0),
		field.Int("animal_handling_modifier").Default(0),
		field.Int("arcana_modifier").Default(0),
		field.Int("athletics_modifier").Default(0),
		field.Int("deception_modifier").Default(0),
		field.Int("history_modifier").Default(0),
		field.Int("insight_modifier").Default(0),
		field.Int("intimidation_modifier").Default(0),
		field.Int("investigation_modifier").Default(0),
		field.Int("medicine_modifier").Default(0),
		field.Int("nature_modifier").Default(0),
		field.Int("perception_modifier").Default(0),
		field.Int("performance_modifier").Default(0),
		field.Int("persuasion_modifier").Default(0),
		field.Int("religion_modifier").Default(0),
		field.Int("sleight_of_hand_modifier").Default(0),
		field.Int("stealth_modifier").Default(0),
		field.Int("survival_modifier").Default(0),

		field.JSON("attacks", []CustomAttack{}).Optional(),
		field.JSON("counters", map[string]Counter{}).Optional(),
		field.JSON("inventory", []string{}).Optional(),

		field.Int("copper").Default(0),
		field.Int("silver").Default(0),
		field.Int("electrum").Default(0),
		field.Int("gold").Default(0),
		field.Int("platinum").Default(0),

		field.String("personality").Optional(),
		field.String("ideals").Optional(),
		field.String("bonds").Optional(),
		field.String("flaws").Optional(),
		field.String("traits").Optional(),

		field.Int("age").Optional(),
		field.Int("height").Optional(),
		field.Float("weight").Optional(),

		field.String("gender").Optional(),
		field.String("size").Default("medium"),

		field.String("skin_color").Optional(),
		field.String("hair_color").Optional(),
		field.String("eye_color").Optional(),

		field.String("appearance").Optional(),

		field.String("languages").Optional(),
		field.Text("notes").Optional(),
		field.Text("private_notes").Optional(),

		field.Time("created_at").Default(time.Now).Immutable(),
		field.Time("updated_at").Default(time.Now).UpdateDefault(time.Now),
	}
}
