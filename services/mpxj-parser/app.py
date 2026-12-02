import os
import tempfile
from datetime import date
from typing import Any

import jpype  # type: ignore[import-not-found]
import mpxj  # type: ignore[import-not-found]  # noqa: F401
from fastapi import FastAPI, File, HTTPException, UploadFile  # type: ignore[import-not-found]

app = FastAPI(title="SABRE MPXJ Parser")

if not jpype.isJVMStarted():
    jpype.startJVM()

UniversalProjectReader = jpype.JClass("org.mpxj.reader.UniversalProjectReader")
TimeUnit = jpype.JClass("org.mpxj.TimeUnit")


def fmt_date(dt: Any) -> str | None:
    if dt is None:
        return None
    s = str(dt)
    return s[:10] if len(s) >= 10 else None


def to_days(duration: Any, defaults: Any) -> int:
    if duration is None:
        return 0
    converted = duration.convertUnits(TimeUnit.DAYS, defaults)
    if converted is None:
        return 0
    return int(round(float(converted.getDuration())))


def get_related_task(rel: Any) -> Any:
    target_fn = getattr(rel, "getTargetTask", None)
    if callable(target_fn):
        return target_fn()
    pred_fn = getattr(rel, "getPredecessorTask", None)
    if callable(pred_fn):
        return pred_fn()
    return None


@app.get("/health")
def health() -> dict[str, str]:
    return {"status": "healthy"}


@app.post("/parse")
async def parse_programme(file: UploadFile = File(...)) -> dict[str, Any]:
    suffix = os.path.splitext(file.filename or "")[1].lower()
    if suffix not in {".pp", ".mpp", ".xml", ".xer"}:
        raise HTTPException(status_code=400, detail="Unsupported file format")

    content = await file.read()
    with tempfile.NamedTemporaryFile(delete=False, suffix=suffix) as tmp:
        tmp.write(content)
        tmp_path = tmp.name

    try:
        project = UniversalProjectReader().read(tmp_path)
    except Exception as exc:
        raise HTTPException(status_code=422, detail=f"Failed to parse programme: {exc}")
    finally:
        if os.path.exists(tmp_path):
            os.remove(tmp_path)

    if project is None:
        raise HTTPException(status_code=422, detail="Could not read programme file")

    props = project.getProjectProperties()
    today = date.today().isoformat()
    data_date = fmt_date(props.getStatusDate()) or fmt_date(props.getStartDate()) or today
    finish_date = fmt_date(props.getFinishDate()) or data_date

    wbs_groups: list[dict[str, Any]] = []
    activities: list[dict[str, Any]] = []
    relationships: list[dict[str, Any]] = []
    uid_to_code: dict[int, str] = {}

    tasks = list(project.getTasks())
    for task in tasks:
        uid = task.getUniqueID()
        if uid is None or int(uid) == 0 or task.getSummary():
            continue
        code = str(task.getWBS() or f"T-{uid}").strip()
        uid_to_code[int(uid)] = code

    for idx, task in enumerate(tasks):
        uid = task.getUniqueID()
        name = str(task.getName() or "").strip()
        if uid is None or int(uid) == 0 or not name:
            continue

        start = fmt_date(task.getStart()) or data_date
        finish = fmt_date(task.getFinish()) or start
        pct = float(task.getPercentageComplete() or 0)

        if task.getSummary():
            code = str(task.getWBS() or f"WBS-{uid}").strip()
            parent = task.getParentTask()
            parent_code = None
            if parent is not None and parent.getUniqueID() and int(parent.getUniqueID()) != 0:
                parent_code = str(parent.getWBS() or f"WBS-{parent.getUniqueID()}").strip()
            wbs_groups.append({
                "code": code,
                "parent_code": parent_code,
                "name": name,
                "sort_order": idx,
                "start_date": start,
                "finish_date": finish,
                "progress_pct": max(0.0, min(100.0, pct)),
            })
            continue

        code = uid_to_code[int(uid)]
        parent = task.getParentTask()
        wbs_code = None
        if parent is not None and parent.getUniqueID() and int(parent.getUniqueID()) != 0:
            wbs_code = str(parent.getWBS() or f"WBS-{parent.getUniqueID()}").strip()

        total_float = to_days(task.getTotalSlack(), props)
        free_float = to_days(task.getFreeSlack(), props)
        is_critical = bool(task.getCritical()) or total_float <= 0
        actual_start = fmt_date(task.getActualStart())
        actual_finish = fmt_date(task.getActualFinish())

        status = "planned"
        if pct >= 100 or actual_finish:
            status = "completed"
        elif is_critical:
            status = "critical"
        elif pct > 0 or actual_start:
            status = "on_track"

        if finish > finish_date:
            finish_date = finish

        activities.append({
            "wbs_code": wbs_code,
            "activity_code": code,
            "name": name,
            "is_milestone": bool(task.getMilestone()),
            "sort_order": idx,
            "planned_start": start,
            "planned_finish": finish,
            "actual_start": actual_start,
            "actual_finish": actual_finish,
            "forecast_start": start,
            "forecast_finish": finish,
            "original_duration_days": max(0, to_days(task.getDuration(), props)),
            "remaining_duration_days": max(0, to_days(task.getRemainingDuration(), props)),
            "total_float_days": total_float,
            "free_float_days": free_float,
            "progress_pct": max(0.0, min(100.0, pct)),
            "status": status,
            "is_critical": is_critical,
        })

        for rel in list(task.getPredecessors() or []):
            pred_task = get_related_task(rel)
            if pred_task is None or pred_task.getUniqueID() is None:
                continue
            pred_code = uid_to_code.get(int(pred_task.getUniqueID()))
            if not pred_code or pred_code == code:
                continue
            rel_type = str(rel.getType() or "FS")
            if rel_type not in {"FS", "SS", "FF", "SF"}:
                rel_type = "FS"
            relationships.append({
                "predecessor_code": pred_code,
                "successor_code": code,
                "link_type": rel_type,
                "lag_days": to_days(rel.getLag(), props),
            })

    return {
        "data_date": data_date,
        "contract_completion_date": finish_date,
        "forecast_completion_date": finish_date,
        "wbs_groups": wbs_groups,
        "activities": activities,
        "relationships": relationships,
    }
