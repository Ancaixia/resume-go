#!/usr/bin/env python3
"""Regenerate the subset CJK font used by the sample PDF generator.

The bundled Microsoft YaHei subset only contains the glyphs used by the
sample resume / job description, keeping it ~65KB instead of several MB.

Usage:
    python tools/subset_font.py

Requires: pip install fonttools
Source font: C:/Windows/Fonts/msyh.ttc (Microsoft YaHei, face 0)
Output:       internal/sample/fonts/msyh.subset.ttf
"""
import os

from fontTools import subset
from fontTools.ttLib import TTFont

SRC = r"C:/Windows/Fonts/msyh.ttc"
OUT = os.path.join(os.path.dirname(__file__), "..", "internal", "sample", "fonts", "msyh.subset.ttf")

TEXT = (
    "张三电话邮箱所在城市教育经历清华大学计算机科学与技术本科硕士深圳技能微服务架构"
    "后端开发工程师职责高并发可用系统参与前端协作交付要求熟练掌握容器化有大模型调用"
    "应用经验优先GoPythonKubernetesPostgreSQLRedisDockergRPC北京大学软件工程理学年月日"
    "：，。、（）-.@ "
)


def main() -> None:
    os.makedirs(os.path.dirname(OUT), exist_ok=True)
    font = TTFont(SRC, fontNumber=0)
    ss = subset.Subsetter(
        options=subset.Options(
            glyph_names=False,
            recalc_bounds=True,
            notdef_outline=True,
            drop_tables=[],
            name_IDs=["*"],
            layout_features="*",
        )
    )
    ss.populate(text=TEXT)
    ss.subset(font)
    font.save(OUT)
    print(f"saved {os.path.abspath(OUT)} ({os.path.getsize(OUT)} bytes)")


if __name__ == "__main__":
    main()
