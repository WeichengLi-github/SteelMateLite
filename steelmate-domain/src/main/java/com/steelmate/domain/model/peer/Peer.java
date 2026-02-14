package com.steelmate.domain.model.peer;

import lombok.Data;

/**
 * 同行档案
 */
@Data
public class Peer {
    private Long id;
    private String companyName; // 公司全称
    private String contactName; // 联系人
    private String phone;       // 电话
    private String wechat;      // 微信
}
