import json
import os
from urllib.parse import urlparse

from django.contrib.auth import get_user_model
from apps.organizations_ext.models import Organization, OrganizationUserRole
from apps.projects.models import Project, ProjectKey
from apps.teams.models import Team

User = get_user_model()

admin_email = os.environ.get("SENTRY_ADMIN_EMAIL", "admin@maxxpixels.com")
admin_password = os.environ.get("SENTRY_ADMIN_PASSWORD", "SentryAdmin123!")
org_name = os.environ.get("SENTRY_ORG_NAME", "MaxxPixels")
org_slug = os.environ.get("SENTRY_ORG_SLUG", "maxxpixels")
public_domain = os.environ.get("GLITCHTIP_DOMAIN", "http://127.0.0.1:8000").rstrip("/")

user, created = User.objects.get_or_create(
    email=admin_email,
    defaults={
        "is_superuser": True,
        "is_staff": True,
        "is_active": True,
        "name": "MaxxPixels Admin",
    },
)
if created or not user.check_password(admin_password):
    user.is_superuser = True
    user.is_staff = True
    user.is_active = True
    user.set_password(admin_password)
    user.save()

org, _ = Organization.objects.get_or_create(
    slug=org_slug,
    defaults={"name": org_name},
)
if org.name != org_name:
    org.name = org_name
    org.save(update_fields=["name"])

org.add_user(user, role=OrganizationUserRole.OWNER)

team, _ = Team.objects.get_or_create(
    slug="engineering",
    organization=org,
)
team.members.add(org.organization_users.get(user=user))

parsed_public = urlparse(public_domain)
public_scheme = parsed_public.scheme or "http"
public_netloc = parsed_public.netloc or "127.0.0.1:8000"

projects_spec = [
    ("api", "go"),
    ("web", "javascript-nextjs"),
    ("admin", "javascript-react"),
    ("mobile", "react-native"),
]

result = {
    "url": public_domain,
    "admin_email": admin_email,
    "organization": org.slug,
    "projects": {},
}

for slug, platform in projects_spec:
    project, _ = Project.objects.get_or_create(
        organization=org,
        slug=slug,
        defaults={
            "name": slug.upper() if slug == "api" else slug.capitalize(),
            "platform": platform,
        },
    )
    project.teams.add(team)

    key = ProjectKey.objects.filter(project=project).order_by("id").first()
    if key is None:
        key = ProjectKey.objects.create(project=project, label="Default")

    pub_key = key.public_key.hex if hasattr(key.public_key, "hex") else str(key.public_key).replace("-", "")
    entry = {
        "id": project.id,
        "platform": project.platform,
        "public_dsn": f"{public_scheme}://{pub_key}@{public_netloc}/{project.id}",
    }
    if slug == "api":
        entry["docker_dsn"] = f"http://{pub_key}@sentry:8000/{project.id}"
    result["projects"][slug] = entry

print("SENTRY_BOOTSTRAP_JSON=" + json.dumps(result))
