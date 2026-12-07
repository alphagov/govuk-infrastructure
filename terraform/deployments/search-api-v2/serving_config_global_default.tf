module "serving_config_global_default" {
  source = "./modules/serving_config"

  id           = "default"
  display_name = "Default (used by live Search API v2)"
  engine_id    = google_discovery_engine_search_engine.govuk_global.engine_id

  boost_control_ids = [
    module.control_global_boost_demote_low.id,
    module.control_global_boost_demote_medium.id,
    module.control_global_boost_demote_low_pages.id,
    module.control_global_boost_demote_pages.id,
    module.control_global_boost_demote_strong.id,
    module.control_global_boost_promote_low.id,
    module.control_global_boost_promote_medium.id,
  ]
  filter_control_ids = [
    module.control_global_filter_temporary_exclusions.id,
  ]
  synonyms_control_ids = [
    module.control_global_synonym_hmrc.id,
    module.control_global_synonym_news.id,
    module.control_global_synonym_cos.id,
    module.control_global_synonym_dcms.id,
    module.control_global_synonym_euss.id,
    module.control_global_synonym_chat.id,
    module.control_global_synonym_id.id,
    module.control_global_synonym_ni.id,
    module.control_global_synonym_nic.id,
    module.control_global_synonym_nin.id,
    module.control_global_synonym_poa.id,
    module.control_global_synonym_reg.id,
    module.control_global_synonym_share_code.id,
    module.control_global_synonym_uc.id,
  ]
}

module "control_global_boost_promote_medium" {
  source = "./modules/control"

  id           = "boost_promote_medium"
  display_name = "Boost: Promote medium"
  engine_id    = google_discovery_engine_search_engine.govuk_global.engine_id
  action = {
    boostAction = {
      filter     = "content_purpose_supergroup: ANY(\"services\") OR document_type: ANY(\"calendar\", \"detailed_guide\", \"document_collection\", \"external_content\", \"organisation\")",
      fixedBoost = 0.2
      dataStore  = google_discovery_engine_data_store.govuk_content.name
    }
  }
}

module "control_global_boost_promote_low" {
  source = "./modules/control"

  id           = "boost_promote_low"
  display_name = "Boost: Promote low"
  engine_id    = google_discovery_engine_search_engine.govuk_global.engine_id
  action = {
    boostAction = {
      filter     = "document_type: ANY(\"guidance\", \"mainstream_browse_page\", \"policy_paper\", \"travel_advice\")",
      fixedBoost = 0.05
      dataStore  = google_discovery_engine_data_store.govuk_content.name
    }
  }
}

module "control_global_boost_demote_low" {
  source = "./modules/control"

  id           = "boost_demote_low"
  display_name = "Boost: Demote low"
  engine_id    = google_discovery_engine_search_engine.govuk_global.engine_id
  action = {
    boostAction = {
      filter     = "document_type: ANY(\"about\", \"taxon\", \"world_news_story\")",
      fixedBoost = -0.25
      dataStore  = google_discovery_engine_data_store.govuk_content.name
    }
  }
}

locals {
  # Pages to demote by 0.25
  # We do not have any pages that are demoted by -0.25 yet. This is a placeholder
  # for when we do. Remove the dummy page when a real page is added.
  demote_pages_low = [
    "/this/page/does/not/exist"
  ]
  demote_pages_low_expr = join(",", [for page in local.demote_pages_low : "\"${page}\""])
}

module "control_global_boost_demote_low_pages" {
  source = "./modules/control"

  id           = "boost_demote_pages_low"
  display_name = "Boost: Demote specific pages low"
  engine_id    = google_discovery_engine_search_engine.govuk_global.engine_id
  action = {
    boostAction = {
      filter     = "link: ANY(${local.demote_pages_low_expr})",
      fixedBoost = -0.25
      dataStore  = google_discovery_engine_data_store.govuk_content.name
    }
  }
}

locals {
  # Pages to demote by 0.5
  demote_pages_medium = [
    "/hmrc-internal-manuals/self-assessment-manual/sam100130",
    "/hmrc-internal-manuals/tax-credits-manual/tcm1000248",
    "/hmrc-internal-manuals/tax-credits-manual/tcm1000267",
    "/hmrc-internal-manuals/tax-credits-manual/tcm1000541",
    "/hmrc-internal-manuals/tax-credits-manual/tcm1000659",
    "/hmrc-internal-manuals/tax-credits-manual/tcm1000398"
  ]
  demote_pages_medium_expr = join(",", [for page in local.demote_pages_medium : "\"${page}\""])
}

module "control_global_boost_demote_medium" {
  source = "./modules/control"

  id           = "boost_demote_medium"
  display_name = "Boost: Demote medium"
  engine_id    = google_discovery_engine_search_engine.govuk_global.engine_id
  action = {
    boostAction = {
      filter     = "link: ANY(${local.demote_pages_medium_expr}) OR document_type: ANY(\"algorithmic_transparency_record\", \"employment_tribunal_decision\", \"foi_release\", \"service_standard_report\") OR organisation_state: ANY(\"devolved\", \"closed\")",
      fixedBoost = -0.5
      dataStore  = google_discovery_engine_data_store.govuk_content.name
    }
  }
}

module "control_global_boost_demote_strong" {
  source = "./modules/control"

  id           = "boost_demote_strong"
  display_name = "Boost: Demote strong"
  engine_id    = google_discovery_engine_search_engine.govuk_global.engine_id
  action = {
    boostAction = {
      filter     = "is_historic = 1",
      fixedBoost = -0.75
      dataStore  = google_discovery_engine_data_store.govuk_content.name
    }
  }
}

module "control_global_boost_demote_pages" {
  source = "./modules/control"

  id           = "boost_demote_pages"
  display_name = "Boost: Demote specific pages"
  engine_id    = google_discovery_engine_search_engine.govuk_global.engine_id
  action = {
    boostAction = {
      filter     = "link: ANY(\"/government/publications/pension-credit-claim-form--2\")",
      fixedBoost = -0.75
      dataStore  = google_discovery_engine_data_store.govuk_content.name
    }
  }
}

locals {
  # Pages to temporarily exclude from search results
  filtered_pages = [
    # It is unclear how terraform will handle an empty filtered_pages array, so this dummy path should not be deleted
    "/example/link/dont-delete-me",
    # GOV.UK app beta (note double appearance of HTML publications)
    "/government/publications/govuk-app-testing-privacy-notice-how-we-use-your-data",
    "/government/publications/govuk-app-testing-privacy-notice-how-we-use-your-data/govuk-app-testing-privacy-notice-how-we-use-your-data",
    # GOV.UK chat is restricted to a private, limited test and should not be easily discoverable
    "/guidance/about-govuk-chat",
    "/guidance/govuk-chat-terms-and-conditions",
  ]
  filtered_pages_expr = join(",", [for page in local.filtered_pages : "\"${page}\""])
}

module "control_global_filter_temporary_exclusions" {
  source = "./modules/control"

  id           = "filter_temporary_exclusions"
  display_name = "Filter: Temporary exclusions"
  engine_id    = google_discovery_engine_search_engine.govuk_global.engine_id

  action = {
    filterAction = {
      filter    = "NOT link: ANY(${local.filtered_pages_expr})"
      dataStore = google_discovery_engine_data_store.govuk_content.name
    }
  }
}

module "control_global_synonym_hmrc" {
  source = "./modules/control"

  id           = "syn_hmrc"
  display_name = "Synonyms: HMRC"
  engine_id    = google_discovery_engine_search_engine.govuk_global.engine_id
  action = {
    synonymsAction = {
      synonyms = [
        "inland revenue",
        "hmrc",
        "hm revenue and customs",
      ]
    }
  }
}

module "control_global_synonym_news" {
  source = "./modules/control"

  id           = "syn_news"
  display_name = "Synonyms: news"
  engine_id    = google_discovery_engine_search_engine.govuk_global.engine_id
  action = {
    synonymsAction = {
      synonyms = [
        "announcements",
        "news",
        "statistics",
      ]
    }
  }
}

module "control_global_synonym_cos" {
  source = "./modules/control"

  id           = "syn_cos"
  display_name = "Synonyms: COS"
  engine_id    = google_discovery_engine_search_engine.govuk_global.engine_id
  action = {
    synonymsAction = {
      synonyms = [
        "cos",
        "certificate of sponsorship",
        "certificates of sponsorship",
      ]
    }
  }
}

module "control_global_synonym_dcms" {
  source = "./modules/control"

  id           = "syn_dcms"
  display_name = "Synonyms: DCMS"
  engine_id    = google_discovery_engine_search_engine.govuk_global.engine_id
  action = {
    synonymsAction = {
      synonyms = [
        "dcms",
        "department for digital culture media and sport",
      ]
    }
  }
}

module "control_global_synonym_euss" {
  source = "./modules/control"

  id           = "syn_euss"
  display_name = "Synonyms: EUSS"
  engine_id    = google_discovery_engine_search_engine.govuk_global.engine_id
  action = {
    synonymsAction = {
      synonyms = [
        "euss",
        "eu settlement scheme",
      ]
    }
  }
}

module "control_global_synonym_chat" {
  source = "./modules/control"

  id           = "syn_chat"
  display_name = "Synonyms: chat"
  engine_id    = google_discovery_engine_search_engine.govuk_global.engine_id
  action = {
    synonymsAction = {
      synonyms = [
        "live chat",
        "webchat",
        "web chat",
        "online chat",
        "contact",
      ]
    }
  }
}

module "control_global_synonym_id" {
  source = "./modules/control"

  id           = "syn_id"
  display_name = "Synonyms: id"
  engine_id    = google_discovery_engine_search_engine.govuk_global.engine_id
  action = {
    synonymsAction = {
      synonyms = [
        "i\u0027d",
        "i\u2018d",
        "i\u2019d",
        "id",
        "i d"
      ]
    }
  }
}

module "control_global_synonym_ni" {
  source = "./modules/control"

  id           = "syn_ni"
  display_name = "Synonyms: NI"
  engine_id    = google_discovery_engine_search_engine.govuk_global.engine_id
  action = {
    synonymsAction = {
      synonyms = [
        "ni",
        "national insurance",
      ]
    }
  }
}

module "control_global_synonym_nic" {
  source = "./modules/control"

  id           = "syn_nic"
  display_name = "Synonyms: NIC"
  engine_id    = google_discovery_engine_search_engine.govuk_global.engine_id
  action = {
    synonymsAction = {
      synonyms = [
        "nic",
        "nics",
        "national insurance contributions",
      ]
    }
  }
}

module "control_global_synonym_nin" {
  source = "./modules/control"

  id           = "syn_nin"
  display_name = "Synonyms: NIN"
  engine_id    = google_discovery_engine_search_engine.govuk_global.engine_id
  action = {
    synonymsAction = {
      synonyms = [
        "nin",
        "nino",
        "national insurance number",
      ]
    }
  }
}

module "control_global_synonym_poa" {
  source = "./modules/control"

  id           = "syn_poa"
  display_name = "Synonyms: POA"
  engine_id    = google_discovery_engine_search_engine.govuk_global.engine_id
  action = {
    synonymsAction = {
      synonyms = [
        "poa",
        "power of attorney",
      ]
    }
  }
}

module "control_global_synonym_reg" {
  source = "./modules/control"

  id           = "syn_reg"
  display_name = "Synonyms: reg"
  engine_id    = google_discovery_engine_search_engine.govuk_global.engine_id
  action = {
    synonymsAction = {
      synonyms = [
        "reg",
        "registration",
      ]
    }
  }
}

module "control_global_synonym_share_code" {
  source = "./modules/control"

  id           = "syn_share_code"
  display_name = "Synonyms: share code"
  engine_id    = google_discovery_engine_search_engine.govuk_global.engine_id
  action = {
    synonymsAction = {
      synonyms = [
        "shercod",
        "share code",
      ]
    }
  }
}

module "control_global_synonym_uc" {
  source = "./modules/control"

  id           = "syn_uc"
  display_name = "Synonyms: UC"
  engine_id    = google_discovery_engine_search_engine.govuk_global.engine_id
  action = {
    synonymsAction = {
      synonyms = [
        "uc",
        "universal credit",
      ]
    }
  }
}
