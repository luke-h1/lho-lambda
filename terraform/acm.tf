resource "aws_acm_certificate" "cert" {
  domain_name       = local.domain_name
  validation_method = "DNS"

  tags = {
    Name    = "${var.project_name} certificate for ${var.env}"
    stage   = var.env
    service = var.project_name
  }

  lifecycle {
    create_before_destroy = true
  }
}

resource "cloudflare_dns_record" "cert_validation" {
  for_each = {
    for o in aws_acm_certificate.cert.domain_validation_options : o.domain_name => o
  }

  zone_id = var.zone_ids[var.root_domain]
  name    = trimsuffix(each.value.resource_record_name, ".")
  type    = "CNAME"
  content = trimsuffix(each.value.resource_record_value, ".")
  ttl     = 1
  proxied = false
  comment = "${var.project_name} certificate validation for ${var.env}"
}

import {
  for_each = var.env == "live" ? { (local.domain_name) = "7a447abfead061bfd07701a765160224" } : {}
  to       = cloudflare_dns_record.cert_validation[each.key]
  id       = "${var.zone_ids[var.root_domain]}/${each.value}"
}

resource "aws_acm_certificate_validation" "cert" {
  certificate_arn         = aws_acm_certificate.cert.arn
  validation_record_fqdns = [for r in cloudflare_dns_record.cert_validation : r.name]

  timeouts {
    create = "10m"
  }
}
