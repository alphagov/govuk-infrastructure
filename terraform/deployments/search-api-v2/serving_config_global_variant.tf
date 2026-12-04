module "serving_config_global_variant" {
  source = "./modules/serving_config"

  id           = "variant"
  display_name = "Variant (used as the 'B' variant when AB testing live Search API v2)"
  engine_id    = google_discovery_engine_search_engine.govuk_global.engine_id

  boost_control_ids = [
    # identical to serving_config_global_default
    module.control_global_boost_promote_medium.id,
    module.control_global_boost_promote_low.id,
    module.control_global_boost_demote_low.id,
    module.control_global_boost_demote_low_pages.id,
    module.control_global_boost_demote_medium.id,
    module.control_global_boost_demote_pages.id,
    module.control_global_boost_demote_strong.id,
  ]
  filter_control_ids = [
    # identical to serving_config_global_default
    module.control_global_filter_temporary_exclusions.id,
  ]
  synonyms_control_ids = [
    # identical to serving_config_global_default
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
